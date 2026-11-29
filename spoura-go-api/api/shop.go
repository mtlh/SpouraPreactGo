package api

import (
	"encoding/json"
	"net/http"
	"spoura/db"
	"spoura/funcs"
	"spoura/types"
	"strconv"
	"strings"

	_ "github.com/tursodatabase/libsql-client-go/libsql"
)

// Return products according to query
//
// Filtering, sorting and pagination all happen in SQL. The previous version selected
// every matching row (including the full description), sorted them in Go and then
// sliced out one page, so the work — and the payload transferred from Turso — grew with
// the size of the catalogue.
const shopPageSize = 12

func ShopHandler(w http.ResponseWriter, r *http.Request) {

	parts := strings.Split(r.URL.Path, "/")
	var query string

	if (len(parts) != 4) || parts[3] == "" {
		query = "%"
	} else {
		query = "%" + funcs.CleanWithQueryString(parts[3]) + "%"
	}

	where := "name LIKE ?"
	args := []any{query}

	typeString := r.URL.Query().Get("type")
	if typeString != "all" && typeString != "" {
		where += " AND type = ?"
		args = append(args, typeString)
	}

	// Stable default ordering: OFFSET pagination needs a deterministic row order, and
	// urlslug doubles as a tiebreaker for equal prices.
	order := " ORDER BY urlslug"
	switch r.URL.Query().Get("sort") {
	case "lowHigh":
		order = " ORDER BY price ASC, urlslug"
	case "highLow":
		order = " ORDER BY price DESC, urlslug"
	}

	page := 1
	if pageString := r.URL.Query().Get("page"); pageString != "" {
		parsed, err := strconv.Atoi(pageString)
		if err != nil || parsed < 1 {
			page = 1
		} else {
			page = parsed
		}
	}

	// Bound the page so (page-1)*shopPageSize cannot overflow before OFFSET.
	const maxShopPage = 1_000_000
	if page > maxShopPage {
		page = 1
	}

	db := db.InitDB()

	var resultCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM Product WHERE "+where, args...).Scan(&resultCount); err != nil {
		funcs.ServerError(w, "shop", err)
		return
	}

	pageArgs := append(args[:len(args):len(args)], shopPageSize, (page-1)*shopPageSize)
	rows, err := db.Query(
		"SELECT imgurl, name, price, urlslug, brand, collection, type FROM Product WHERE "+where+order+" LIMIT ? OFFSET ?",
		pageArgs...,
	)
	if err != nil {
		funcs.ServerError(w, "shop", err)
		return
	}
	defer rows.Close()

	products := []types.Product{}
	for rows.Next() {
		var product types.Product
		if err := rows.Scan(
			&product.ImgURL, &product.Name,
			&product.Price, &product.URLSlug,
			&product.Brand, &product.Collection,
			&product.Type); err != nil {
			funcs.ServerError(w, "shop", err)
			return
		}
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		funcs.ServerError(w, "shop", err)
		return
	}

	data := map[string]interface{}{
		"products":    products,
		"page":        page,
		"resultCount": resultCount,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		funcs.ServerError(w, "shop", err)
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
