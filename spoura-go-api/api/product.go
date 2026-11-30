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

func BrandHandler(w http.ResponseWriter, r *http.Request, brandSlug string) {
	db := db.InitDB()

	type productResult struct {
		products []types.Product
		err      error
	}
	type collectionResult struct {
		collections []types.BrandCollection
		err         error
	}
	type brandResult struct {
		brand types.Brand
		err   error
	}

	// Buffered channels ensure the goroutines can always finish even if the
	// handler returns early. Results travel over the channels instead of the
	// goroutines writing to the ResponseWriter, which is not safe to do
	// concurrently.
	productChan := make(chan productResult, 1)
	collectionChan := make(chan collectionResult, 1)
	brandChan := make(chan brandResult, 1)

	go func() {
		products, err := funcs.GetProducts(db, brandSlug)
		productChan <- productResult{products: products, err: err}
	}()

	go func() {
		collections, err := funcs.GetCollection(db, brandSlug)
		collectionChan <- collectionResult{collections: collections, err: err}
	}()

	go func() {
		loadedBrand, err := funcs.GetBrand(db, brandSlug)
		brandChan <- brandResult{brand: loadedBrand, err: err}
	}()

	// Wait for all goroutines to finish and receive results
	productRes := <-productChan
	collectionRes := <-collectionChan
	brandRes := <-brandChan

	if productRes.err != nil {
		funcs.ServerError(w, "brand: product query failed", productRes.err)
		return
	}
	if collectionRes.err != nil {
		funcs.ServerError(w, "brand: collection query failed", collectionRes.err)
		return
	}
	if brandRes.err != nil {
		funcs.ServerError(w, "brand: brand query failed", brandRes.err)
		return
	}

	brand := brandRes.brand
	brand.Products = productRes.products
	brand.Collection = collectionRes.collections

	jsonData, err := json.Marshal(brand)
	if err != nil {
		funcs.ServerError(w, "product", err)
		return
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")
	funcs.SetPublicCache(w, 300)

	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

func MainProductHandler(w http.ResponseWriter, r *http.Request) {

	parts := strings.Split(r.URL.Path, "/")
	var urlslug string

	if len(parts) != 4 || parts[3] == "" {
		http.Error(w, "Slug not found in URL -> follow /api/method/URLSLUG", http.StatusBadRequest)
		return
	} else {
		urlslug = funcs.CleanString(parts[3])
	}

	if parts[2] == "brand" {
		BrandHandler(w, r, urlslug)
	} else if parts[2] == "product" {
		ProductHandler(w, r, urlslug)
	} else {
		CollectionHandler(w, r, urlslug)
	}

}

func ProductHandler(w http.ResponseWriter, r *http.Request, urlslug string) {

	db := db.InitDB()
	rows, err := db.Query("SELECT * FROM Product WHERE urlslug = ?", urlslug)
	if err != nil {
		funcs.ServerError(w, "product", err)
		return
	}
	defer rows.Close()

	var product types.Product
	for rows.Next() {
		if err := rows.Scan(
			&product.ImgURL, &product.Name,
			&product.Price, &product.URLSlug,
			&product.Brand, &product.Collection,
			&product.Type, &product.Description); err != nil {
			funcs.ServerError(w, "product", err)
			return
		}
	}

	if err := rows.Err(); err != nil {
		funcs.ServerError(w, "product", err)
		return
	}

	jsonData, err := json.Marshal(product)
	if err != nil {
		funcs.ServerError(w, "product", err)
		return
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")
	funcs.SetPublicCache(w, 300)

	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

func CollectionHandler(w http.ResponseWriter, r *http.Request, collectionSlug string) {
	db := db.InitDB()
	rows, err := db.Query("SELECT name, description, imgURL, urlslug FROM Collection WHERE urlslug = ?", collectionSlug)
	if err != nil {
		funcs.ServerError(w, "product", err)
		return
	}
	defer rows.Close()

	var collection types.Collection
	for rows.Next() {
		if err := rows.Scan(
			&collection.Name, &collection.Description,
			&collection.ImgURL, &collection.URLSlug); err != nil {
			funcs.ServerError(w, "product", err)
			return
		}
	}

	if err := rows.Err(); err != nil {
		funcs.ServerError(w, "product", err)
		return
	}

	rows, err = db.Query("SELECT * FROM Product WHERE collection = ?", collectionSlug)
	if err != nil {
		funcs.ServerError(w, "product", err)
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
			&product.Type, &product.Description); err != nil {
			funcs.ServerError(w, "product", err)
			return
		}
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		funcs.ServerError(w, "product", err)
		return
	}

	collection.Products = products

	jsonData, err := json.Marshal(collection)
	if err != nil {
		funcs.ServerError(w, "product", err)
		return
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")
	funcs.SetPublicCache(w, 300)

	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}
