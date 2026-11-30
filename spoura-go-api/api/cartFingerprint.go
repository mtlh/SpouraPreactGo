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

// writeFingerprintField writes a self-delimiting field: its byte length, a
// colon, then the exact bytes. This prevents values containing the separators
// (or newlines) from producing the same encoding as a different field split.
func writeFingerprintField(b *strings.Builder, value string) {
	b.WriteString(strconv.Itoa(len(value)))
	b.WriteByte(':')
	b.WriteString(value)
}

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

		var line strings.Builder
		writeFingerprintField(&line, item.URLslug)
		writeFingerprintField(&line, item.Size)
		writeFingerprintField(&line, strconv.Itoa(quantity))
		writeFingerprintField(&line, strconv.FormatInt(int64(math.Round(item.Price*100)), 10))
		lines = append(lines, line.String())
	}

	// Sorting makes the digest independent of cart order. The count and each
	// line length are part of the encoding, so concatenation is unambiguous.
	sort.Strings(lines)
	var canonical strings.Builder
	canonical.WriteString(strconv.Itoa(len(lines)))
	canonical.WriteByte(';')
	for _, line := range lines {
		canonical.WriteString(strconv.Itoa(len(line)))
		canonical.WriteByte(':')
		canonical.WriteString(line)
	}

	sum := sha256.Sum256([]byte(canonical.String()))
	return hex.EncodeToString(sum[:]), nil
}
