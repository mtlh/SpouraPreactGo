package api

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"sort"
	"spoura/types"
	"strconv"
	"strings"
)

// cartFingerprint returns a stable digest of the items that make up an order.
// It is stored in the PaymentIntent metadata so confirmation can prove the
// cart was not swapped for different products with the same total.
func cartFingerprint(cart []types.CartItem) (string, error) {
	lines := make([]string, 0, len(cart))
	for _, item := range cart {
		quantity, err := strconv.Atoi(item.Quantity)
		if err != nil || quantity < 1 || quantity > maxCartQuantity {
			return "", errInvalidCartItem
		}
		if math.IsNaN(item.Price) || math.IsInf(item.Price, 0) || item.Price < 0 {
			return "", errInvalidCartItem
		}

		// Normalise quantity and price so formatting differences cannot change
		// the digest for the same order.
		lines = append(lines, strings.Join([]string{
			item.URLslug,
			item.Size,
			strconv.Itoa(quantity),
			strconv.FormatInt(int64(math.Round(item.Price*100)), 10),
		}, "|"))
	}

	sort.Strings(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(sum[:]), nil
}
