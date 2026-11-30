package api

import (
	"encoding/json"
	"log"
	"net/http"
	"spoura/db"
	"spoura/funcs"
	"spoura/types"
	"strconv"
	"strings"

	_ "github.com/tursodatabase/libsql-client-go/libsql"
)

const (
	maxCartQuantity = 10
	maxShoeSize     = 99
)

// Process session key if given, return user object

func CartHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	parts := strings.Split(r.URL.Path, "/")

	// /api/cart/{add|remove}/{product}/{quantity}/{size}/{key}
	if len(parts) < 8 {
		http.Error(w, "URL not structured correctly -> follow /api/cart/method/product/quantity/size/key", http.StatusBadRequest)
		return
	}

	doremove := true
	switch parts[3] {
	case "add":
		doremove = false
	case "remove":
		doremove = true
	default:
		http.Error(w, "Unknown cart method -> use add or remove", http.StatusBadRequest)
		return
	}

	productSlug := funcs.CleanString(parts[4])
	if productSlug == "" {
		http.Error(w, "Product not given", http.StatusBadRequest)
		return
	}

	quantity := funcs.NumberOnly(parts[5])
	if quantity < 1 || quantity > maxCartQuantity {
		http.Error(w, "Invalid quantity", http.StatusBadRequest)
		return
	}

	size := funcs.NumberOnly(parts[6])
	if size < 1 || size > maxShoeSize {
		http.Error(w, "Invalid size", http.StatusBadRequest)
		return
	}

	keyString, err := funcs.SessionKeyFromPath(parts, 7)
	if err != nil {
		http.Error(w, "Invalid session.", http.StatusUnauthorized)
		return
	}

	db := db.InitDB()

	rows, err := db.Query("SELECT User.id, User.cart FROM Session JOIN User ON Session.userid = User.id WHERE Session.key = ?", keyString)
	if err != nil {
		log.Print("cart: session lookup failed:", err)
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
			log.Print("cart: session scan failed:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		json.Unmarshal([]byte(cartJSON), &cart)
		found = true
	}

	if err := rows.Err(); err != nil {
		log.Print("cart: session rows failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if !found {
		http.Error(w, "Invalid session.", http.StatusUnauthorized)
		return
	}

	rows, err = db.Query("SELECT Name, Price, URLSlug, ImgURL FROM Product WHERE urlslug = ?", productSlug)
	if err != nil {
		log.Print("cart: product lookup failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	NewItem := types.CartItem{
		Size:     strconv.Itoa(size),
		Quantity: strconv.Itoa(quantity),
	}
	productFound := false
	for rows.Next() {
		if err := rows.Scan(&NewItem.Name, &NewItem.Price, &NewItem.URLslug, &NewItem.ImgURL); err != nil {
			log.Print("cart: product scan failed:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		productFound = true
	}

	if err := rows.Err(); err != nil {
		log.Print("cart: product rows failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if !productFound {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	if doremove {
		for i, item := range cart {
			if item.URLslug == NewItem.URLslug && item.Quantity == NewItem.Quantity && item.Size == NewItem.Size {
				cart = append(cart[:i], cart[i+1:]...)
				break
			}
		}
	} else {
		cart = append(cart, NewItem)
	}

	if cart == nil {
		cart = []types.CartItem{}
	}

	jsonData, err := json.Marshal(cart)
	if err != nil {
		log.Print("cart: response encoding failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if _, err = db.Exec("UPDATE User SET cart = ? WHERE id = ?", jsonData, userID); err != nil {
		log.Print("cart: update failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	funcs.SetPrivateNoStore(w)

	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}
