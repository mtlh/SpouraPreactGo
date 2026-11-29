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

	// loop cart and get total price & number of items
	var totalPrice float64
	var itemCount int
	for _, item := range cart {
		totalPrice += item.Price
		itemCount++
	}

	stripe.Key = os.Getenv("STRIPE_SECRET")
	params := &stripe.PaymentIntentParams{
		Amount:           stripe.Int64(2000),
		Currency:         stripe.String(string(stripe.CurrencyGBP)),
		SetupFutureUsage: stripe.String("off_session"),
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
		CartTotal:    totalPrice,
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
