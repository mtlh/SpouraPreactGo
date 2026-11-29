package api

import (
	"encoding/json"
	"log"
	"net/http"
	"spoura/db"
	"spoura/funcs"
	"spoura/types"
	"strings"

	_ "github.com/tursodatabase/libsql-client-go/libsql"
)

// Process session key if given, return user object

func ClearCartHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	parts := strings.Split(r.URL.Path, "/")

	// /api/clearcart/{key}
	if len(parts) < 4 {
		http.Error(w, "Key not found in URL -> follow /api/clearcart/key", http.StatusBadRequest)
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

	for _, item := range cart {
		if _, err := db.Exec("INSERT INTO `Order` (userid, producturlslug, quantity, size, date) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)", userID, item.URLslug, item.Quantity, item.Size); err != nil {
			log.Print("clearcart: order insert failed:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}

	// cart is a JSON array, so it must be reset to an empty array and not an object.
	if _, err = db.Exec("UPDATE User SET cart = '[]' WHERE id = ?", userID); err != nil {
		log.Print("clearcart: cart reset failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	funcs.SetPrivateNoStore(w)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Order logged and cart cleared."))
}
