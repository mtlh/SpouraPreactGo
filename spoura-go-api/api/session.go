package api

import (
	"encoding/json"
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
	keyString := strings.Join(parts[3:], "/")

	if len(parts) < 3 || keyString == "" {
		http.Error(w, "Key not found in URL -> follow /api/session/key", http.StatusBadRequest)
		return
	}

	if keyString[len(keyString)-1] != '=' {
		keyString += "="
	}
	keyString, err := funcs.DecryptWithPrivateKey(keyString)
	if err != nil {
		http.Error(w, "Invalid session", http.StatusUnauthorized)
		return
	}

	db := db.InitDB()
	rows, err := db.Query("SELECT User.id, User.email, User.nickname, User.cart, User.favourites FROM User JOIN Session ON Session.userid = User.id WHERE Session.key = ?", keyString)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var user types.User
	var cartJSON, favouritesJSON string
	for rows.Next() {
		if err := rows.Scan(
			&user.ID, &user.Email, &user.Nickname,
			&cartJSON, &favouritesJSON); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.Unmarshal([]byte(cartJSON), &user.Cart)
		json.Unmarshal([]byte(favouritesJSON), &user.Favourites)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if user.Email == nil {
		http.Error(w, "Session not found", http.StatusUnauthorized)
		return
	}

	autocompleteProducts, err := funcs.GetAutocompleteProducts()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	userMap := map[string]interface{}{
		"ID":           user.ID,
		"Nickname":     user.Nickname,
		"Cart":         user.Cart,
		"Favourites":   user.Favourites,
		"Autocomplete": autocompleteProducts,
	}
	userMap["Email"] = *user.Email

	jsonData, err := json.Marshal(userMap)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	funcs.SetPrivateNoStore(w)

	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}
