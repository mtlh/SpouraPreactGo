package funcs

import (
	"sync"
	"time"

	"spoura/db"
	"spoura/types"
)

// The product catalogue changes rarely, but the session endpoint runs on every page load
// and used to read every product row just to power the header's search box. Cache the
// list in the warm function instance for a few minutes.
//
// This lives in funcs rather than api: Vercel treats every api/*.go file as a serverless
// function entrypoint, so a source file there without an exported handler fails the build.
const autocompleteTTL = 5 * time.Minute

var (
	autocompleteMu    sync.RWMutex
	autocompleteAt    time.Time
	autocompleteValue []types.ProductAutocomplete
)

func GetAutocompleteProducts() ([]types.ProductAutocomplete, error) {
	autocompleteMu.RLock()
	cached := autocompleteValue
	fetchedAt := autocompleteAt
	autocompleteMu.RUnlock()

	if cached != nil && time.Since(fetchedAt) < autocompleteTTL {
		return cached, nil
	}

	rows, err := db.InitDB().Query("SELECT urlslug, name FROM Product")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []types.ProductAutocomplete{}
	for rows.Next() {
		var product types.ProductAutocomplete
		if err := rows.Scan(&product.URLSlug, &product.Name); err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	autocompleteMu.Lock()
	autocompleteValue = products
	autocompleteAt = time.Now()
	autocompleteMu.Unlock()

	return products, nil
}
