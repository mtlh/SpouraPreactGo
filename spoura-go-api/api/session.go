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

func SessionHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	parts := strings.Split(r.URL.Path, "/")

	// Decrypt the key without indexing the path directly: missing or empty
	// keys previously caused an index-out-of-range panic.
	keyString, err := funcs.SessionKeyFromPath(parts, 3)
	if err != nil {
		http.Error(w, "Invalid session.", http.StatusUnauthorized)
		return
	}

	db := db.InitDB()

	rows, err := db.Query("SELECT User.id, User.email, User.nickname, User.cart, User.favourites FROM User JOIN Session ON Session.userid = User.id WHERE Session.key = ?", keyString)
	if err != nil {
		log.Print("session: user lookup failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var user types.User
	var cartJSON, favouritesJSON string
	found := false
	for rows.Next() {
		if err := rows.Scan(
			&user.ID, &user.Email, &user.Nickname,
			&cartJSON, &favouritesJSON); err != nil {
			log.Print("session: user scan failed:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		json.Unmarshal([]byte(cartJSON), &user.Cart)
		json.Unmarshal([]byte(favouritesJSON), &user.Favourites)
		found = true
	}

	if err := rows.Err(); err != nil {
		log.Print("session: user rows failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if !found {
		http.Error(w, "Invalid session.", http.StatusUnauthorized)
		return
	}

	if user.Email == nil {
		http.Error(w, "Session not found", http.StatusUnauthorized)
		return
	}

	autocompleteProducts, err := funcs.GetAutocompleteProducts()
	if err != nil {
		log.Print("session: product lookup failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	email := ""
	if user.Email != nil {
		email = *user.Email
	}

	userMap := map[string]interface{}{
		"ID":           user.ID,
		"Nickname":     user.Nickname,
		"Cart":         user.Cart,
		"Favourites":   user.Favourites,
		"Autocomplete": autocompleteProducts,
		"Email":        email,
	}

	jsonData, err := json.Marshal(userMap)
	if err != nil {
		log.Print("session: response encoding failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	funcs.SetPrivateNoStore(w)

	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}
