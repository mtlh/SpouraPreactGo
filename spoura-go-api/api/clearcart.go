package api

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"regexp"
	"spoura/db"
	"spoura/funcs"
	"spoura/types"
	"strings"

	"github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/paymentintent"
	_ "github.com/tursodatabase/libsql-client-go/libsql"
)

// Stripe PaymentIntent IDs use the pi_ prefix followed by base62 characters.
var paymentIntentIDPattern = regexp.MustCompile(`^pi_[A-Za-z0-9]{1,64}$`)

// Process session key if given, return user object

func ClearCartHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	parts := strings.Split(r.URL.Path, "/")

	// /api/clearcart/{key}?payment_intent={id}
	if len(parts) < 4 {
		http.Error(w, "Key not found in URL -> follow /api/clearcart/key", http.StatusBadRequest)
		return
	}

	keyString, err := funcs.SessionKeyFromPath(parts, 3)
	if err != nil {
		http.Error(w, "Invalid session.", http.StatusUnauthorized)
		return
	}
	sessionHash := funcs.SessionKeyHash(keyString)

	// A successful redirect on the frontend is not proof of payment: the query
	// string is fully client controlled. Orders are only recorded after the
	// referenced Stripe PaymentIntent has been verified server side.
	paymentIntentID := strings.TrimSpace(r.URL.Query().Get("payment_intent"))
	if paymentIntentID == "" {
		http.Error(w, "Payment confirmation required.", http.StatusPaymentRequired)
		return
	}
	if !paymentIntentIDPattern.MatchString(paymentIntentID) {
		http.Error(w, "Invalid payment intent.", http.StatusBadRequest)
		return
	}

	db := db.InitDB()

	// The unique primary key on ConsumedIntent is the atomic gate used below.
	// sessionhash records which session consumed the intent so a retry from a
	// different session cannot be reported as that session's success.
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS ConsumedIntent (
		intentid VARCHAR(64) PRIMARY KEY,
		sessionhash VARCHAR(64) NOT NULL DEFAULT '',
		consumed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`); err != nil {
		log.Print("clearcart: consumed intent table setup failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	// Best-effort upgrade for a table created by an earlier build. The error is
	// expected when the column already exists.
	_, _ = db.Exec("ALTER TABLE ConsumedIntent ADD COLUMN sessionhash VARCHAR(64) NOT NULL DEFAULT ''")

	rows, err := db.Query("SELECT User.id, User.cart FROM Session JOIN User ON Session.userid = User.id WHERE Session.key = ?", keyString)
	if err != nil {
		log.Print("clearcart: session lookup failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var cartJSON string
	var userID int
	var cart []types.CartItem
	found := false
	for rows.Next() {
		if err := rows.Scan(&userID, &cartJSON); err != nil {
			log.Print("clearcart: session scan failed:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		json.Unmarshal([]byte(cartJSON), &cart)
		found = true
	}

	if err := rows.Err(); err != nil {
		log.Print("clearcart: session rows failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if !found {
		http.Error(w, "Invalid session.", http.StatusUnauthorized)
		return
	}

	if len(cart) == 0 {
		// The cart is already clear: if this intent was consumed, this is a
		// harmless retry (for example a refresh in a new tab) and the order was
		// already recorded.
		var existing string
		err := db.QueryRow("SELECT intentid FROM ConsumedIntent WHERE intentid = ? AND sessionhash = ?", paymentIntentID, sessionHash).Scan(&existing)
		if err == nil {
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Order already logged and cart cleared."))
			return
		}
		if err != sql.ErrNoRows {
			log.Print("clearcart: consumed intent lookup failed:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		http.Error(w, "Cart is empty.", http.StatusBadRequest)
		return
	}

	_, expectedPence, _, err := calculateCartTotals(cart)
	if err != nil {
		http.Error(w, "Invalid cart.", http.StatusBadRequest)
		return
	}

	fingerprint, err := cartFingerprint(cart)
	if err != nil {
		http.Error(w, "Invalid cart.", http.StatusBadRequest)
		return
	}

	secret := os.Getenv("STRIPE_SECRET")
	if secret == "" {
		log.Print("clearcart: STRIPE_SECRET is not configured")
		http.Error(w, "Payment is not configured.", http.StatusInternalServerError)
		return
	}
	stripe.Key = secret

	intent, err := paymentintent.Get(paymentIntentID, nil)
	if err != nil {
		log.Print("clearcart: stripe lookup failed:", err)
		http.Error(w, "Unable to verify payment.", http.StatusBadGateway)
		return
	}

	if intent.Status != "succeeded" ||
		intent.Currency != stripe.CurrencyGBP ||
		intent.AmountReceived != expectedPence {
		http.Error(w, "Payment has not been completed.", http.StatusPaymentRequired)
		return
	}

	// The intent must belong to this session and to exactly this cart. Checking
	// only the total would let a customer pay for one basket and order another
	// of equal value.
	if intent.Metadata == nil ||
		intent.Metadata["session"] != sessionHash ||
		intent.Metadata["cart"] != fingerprint {
		http.Error(w, "Payment does not match the current cart.", http.StatusUnprocessableEntity)
		return
	}

	// Pre-check the legacy metadata marker, but do not rely on it: two
	// concurrent requests can both read it before either write lands.
	if intent.Metadata["consumed"] == "true" {
		http.Error(w, "Payment has already been used.", http.StatusConflict)
		return
	}

	// The unique primary key on ConsumedIntent is the atomic gate. It is
	// written in the same transaction as the order rows, so exactly one of two
	// concurrent requests can consume a PaymentIntent.
	tx, err := db.Begin()
	if err != nil {
		log.Print("clearcart: transaction begin failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	result, err := tx.Exec("INSERT OR IGNORE INTO ConsumedIntent (intentid, sessionhash) VALUES (?, ?)", intent.ID, sessionHash)
	if err != nil {
		log.Print("clearcart: consumed intent insert failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		log.Print("clearcart: consumed intent rows affected failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if inserted == 0 {
		http.Error(w, "Payment has already been used.", http.StatusConflict)
		return
	}

	// Clear the cart only if it is still the exact snapshot that was paid for.
	// A concurrent cart edit must not be silently discarded.
	resetResult, err := tx.Exec("UPDATE User SET cart = '[]' WHERE id = ? AND cart = ?", userID, cartJSON)
	if err != nil {
		log.Print("clearcart: cart reset failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	reset, err := resetResult.RowsAffected()
	if err != nil {
		log.Print("clearcart: cart reset rows affected failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if reset == 0 {
		http.Error(w, "Cart changed during checkout. No order was recorded.", http.StatusPreconditionFailed)
		return
	}

	for _, item := range cart {
		if _, err := tx.Exec("INSERT INTO `Order` (userid, producturlslug, quantity, size, date) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)", userID, item.URLslug, item.Quantity, item.Size); err != nil {
			log.Print("clearcart: order insert failed:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}

	if err := tx.Commit(); err != nil {
		log.Print("clearcart: transaction commit failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	funcs.SetPrivateNoStore(w)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Order logged and cart cleared."))
}
