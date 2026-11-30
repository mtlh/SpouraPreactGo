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

func FavouriteHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	parts := strings.Split(r.URL.Path, "/")

	// /api/favourite/{product}/{key}
	if len(parts) < 5 {
		http.Error(w, "URL not structured correctly -> follow /api/favourite/product/key", http.StatusBadRequest)
		return
	}

	productSlug := funcs.CleanString(parts[3])
	if productSlug == "" {
		http.Error(w, "Product not given", http.StatusBadRequest)
		return
	}

	keyString, err := funcs.SessionKeyFromPath(parts, 4)
	if err != nil {
		http.Error(w, "Invalid session.", http.StatusUnauthorized)
		return
	}

	db := db.InitDB()

	rows, err := db.Query("SELECT User.id, User.favourites FROM Session JOIN User ON Session.userid = User.id WHERE Session.key = ?", keyString)
	if err != nil {
		log.Print("favourite: session lookup failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var favouritesJSON string
	var userID int
	var favourites []types.FavouriteItem
	found := false
	for rows.Next() {
		if err := rows.Scan(&userID, &favouritesJSON); err != nil {
			log.Print("favourite: session scan failed:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		json.Unmarshal([]byte(favouritesJSON), &favourites)
		found = true
	}

	if err := rows.Err(); err != nil {
		log.Print("favourite: session rows failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if !found {
		http.Error(w, "Invalid session.", http.StatusUnauthorized)
		return
	}

	rows, err = db.Query("SELECT Name, Price, URLSlug, ImgURL FROM Product WHERE urlslug = ?", productSlug)
	if err != nil {
		log.Print("favourite: product lookup failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var NewItem types.FavouriteItem
	productFound := false
	for rows.Next() {
		if err := rows.Scan(&NewItem.Name, &NewItem.Price, &NewItem.URLslug, &NewItem.ImgURL); err != nil {
			log.Print("favourite: product scan failed:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		productFound = true
	}

	if err := rows.Err(); err != nil {
		log.Print("favourite: product rows failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if !productFound {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	// Remove the product if it is already a favourite, otherwise add it.
	favourites2 := favourites
	didremove := false
	for i, item := range favourites {
		if item.URLslug == NewItem.URLslug {
			favourites2 = append(favourites[:i], favourites[i+1:]...)
			didremove = true
			break
		}
	}

	if !didremove {
		favourites2 = append(favourites2, NewItem)
	}

	if favourites2 == nil {
		favourites2 = []types.FavouriteItem{}
	}

	jsonData, err := json.Marshal(favourites2)
	if err != nil {
		log.Print("favourite: response encoding failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if _, err = db.Exec("UPDATE User SET favourites = ? WHERE id = ?", jsonData, userID); err != nil {
		log.Print("favourite: update failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	funcs.SetPrivateNoStore(w)

	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}
