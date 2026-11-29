package api

import (
	"errors"
	"math"
	"spoura/types"
	"strconv"
)

const (
	// shippingFee is charged on orders at or below freeShippingThreshold.
	shippingFee           = 4.99
	freeShippingThreshold = 50.00
	// stripeMinAmountPence is the smallest charge Stripe accepts for GBP.
	stripeMinAmountPence = 30
)

var errInvalidCartItem = errors.New("invalid cart item")

// maxSubtotal keeps the pence conversion inside int64. Prices are realistic,
// but a malformed cart must not be able to overflow the accumulated total.
const maxSubtotal = float64(1<<63-1) / 100

// calculateCartTotals derives the authoritative cart totals from the stored
// cart. Prices always come from the product rows written by CartHandler, never
// from the client, and quantities are re-validated here so a malformed cart
// cannot produce a negative or absurd total.
//
// It returns the item subtotal, the amount to charge in pence (subtotal plus
// shipping) and the total number of items.
func calculateCartTotals(cart []types.CartItem) (subtotal float64, amountPence int64, itemCount int, err error) {
	for _, item := range cart {
		quantity, convErr := strconv.Atoi(item.Quantity)
		if convErr != nil || quantity < 1 || quantity > maxCartQuantity {
			return 0, 0, 0, errInvalidCartItem
		}
		if math.IsNaN(item.Price) || math.IsInf(item.Price, 0) || item.Price < 0 {
			return 0, 0, 0, errInvalidCartItem
		}

		subtotal += item.Price * float64(quantity)
		itemCount += quantity
	}

	// Round to whole pence so floating point drift cannot change the charge.
	subtotal = math.Round(subtotal*100) / 100
	if math.IsNaN(subtotal) || math.IsInf(subtotal, 0) || subtotal > maxSubtotal {
		return 0, 0, 0, errInvalidCartItem
	}

	shipping := 0.0
	if subtotal > 0 && subtotal <= freeShippingThreshold {
		shipping = shippingFee
	}

	total := subtotal + shipping
	if math.IsInf(total, 0) || total > maxSubtotal {
		return 0, 0, 0, errInvalidCartItem
	}

	amountPence = int64(math.Round(total * 100))
	return subtotal, amountPence, itemCount, nil
}
