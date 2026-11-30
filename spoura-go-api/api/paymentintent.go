package api

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"spoura/db"
	"spoura/funcs"
	"spoura/types"
	"strings"

	"github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/paymentintent"
)

func PaymentIntentHandler(w http.ResponseWriter, r *http.Request) {

	parts := strings.Split(r.URL.Path, "/")

	// /api/paymentintent/{key}
	if len(parts) < 4 {
		http.Error(w, "URL not structured correctly -> follow /api/paymentintent/key", http.StatusBadRequest)
		return
	}

	keyString, err := funcs.SessionKeyFromPath(parts, 3)
	if err != nil {
		http.Error(w, "Invalid session.", http.StatusUnauthorized)
		return
	}

	db := db.InitDB()
	rows, err := db.Query("SELECT User.id, User.cart FROM Session JOIN User ON Session.userid = User.id WHERE Session.key = ?", keyString)
	if err != nil {
		log.Print("paymentintent: session lookup failed:", err)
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
			log.Print("paymentintent: session scan failed:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		json.Unmarshal([]byte(cartJSON), &cart)
		found = true
	}

	if err := rows.Err(); err != nil {
		log.Print("paymentintent: session rows failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if !found {
		http.Error(w, "Invalid session.", http.StatusUnauthorized)
		return
	}

	// Derive totals from the stored cart. The client never supplies a price,
	// and quantity is re-validated so the amount charged always matches the
	// items in the cart.
	_, amountPence, itemCount, err := calculateCartTotals(cart)
	if err != nil {
		http.Error(w, "Invalid cart.", http.StatusBadRequest)
		return
	}
	if amountPence < stripeMinAmountPence {
		http.Error(w, "Cart is empty.", http.StatusBadRequest)
		return
	}

	// Bind the exact cart contents, not just the total: otherwise a customer
	// could pay for one basket and confirm a different basket of equal value.
	fingerprint, err := cartFingerprint(cart)
	if err != nil {
		http.Error(w, "Invalid cart.", http.StatusBadRequest)
		return
	}

	secret := os.Getenv("STRIPE_SECRET")
	if secret == "" {
		log.Print("paymentintent: STRIPE_SECRET is not configured")
		http.Error(w, "Payment is not configured.", http.StatusInternalServerError)
		return
	}
	stripe.Key = secret

	params := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(amountPence),
		Currency: stripe.String(string(stripe.CurrencyGBP)),
		// Bind the intent to this session and to these exact items so it cannot
		// be replayed by another user or used to order a different cart.
		Metadata: map[string]string{
			"session": funcs.SessionKeyHash(keyString),
			"cart":    fingerprint,
		},
	}
	result, err := paymentintent.New(params)
	if err != nil {
		log.Print("paymentintent: stripe request failed:", err)
		http.Error(w, "Unable to create payment intent", http.StatusBadGateway)
		return
	}

	// Return only the client intent ID
	response := struct {
		ClientSecret string  `json:"clientSecret"`
		CartTotal    float64 `json:"cartTotal"`
		ItemCount    int     `json:"itemCount"`
	}{
		ClientSecret: result.ClientSecret,
		CartTotal:    float64(amountPence) / 100,
		ItemCount:    itemCount,
	}

	jsonResponse, err := json.Marshal(response)
	if err != nil {
		log.Print("paymentintent: response encoding failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")
	funcs.SetPrivateNoStore(w)

	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}
