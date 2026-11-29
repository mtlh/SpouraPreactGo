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

// Get random 6 product records

func FeaturedHandler(w http.ResponseWriter, r *http.Request) {

	parts := strings.Split(r.URL.Path, "/")
	var limit int

	if len(parts) <= 3 {
		limit = 3
	} else {
		limit = funcs.NumberOnly(parts[3])
		if limit == 0 {
			limit = 3
		}
	}

	// Cap the caller-supplied limit so a single request cannot dump the whole
	// catalogue (or force an expensive random sort) with a huge value.
	const maxFeaturedLimit = 24
	if limit > maxFeaturedLimit {
		limit = maxFeaturedLimit
	}

	db := db.InitDB()
	rows, err := db.Query("SELECT imgurl, name, price, urlslug, brand, collection, type FROM Product ORDER BY RANDOM() LIMIT ?", limit)
	if err != nil {
		funcs.ServerError(w, "featured: query failed", err)
		return
	}
	defer rows.Close()

	var products []types.Product
	for rows.Next() {
		var product types.Product
		if err := rows.Scan(
			&product.ImgURL, &product.Name,
			&product.Price, &product.URLSlug,
			&product.Brand, &product.Collection,
			&product.Type); err != nil {
			funcs.ServerError(w, "featured", err)
			return
		}
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		funcs.ServerError(w, "featured", err)
		return
	}

	jsonData, err := json.Marshal(products)
	if err != nil {
		funcs.ServerError(w, "featured", err)
		return
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")
	funcs.SetPublicCache(w, 60)

	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}
