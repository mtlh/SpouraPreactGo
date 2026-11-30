package api

import (
	"spoura/types"
	"testing"
)

func TestCartFingerprintIsOrderIndependent(t *testing.T) {
	a := []types.CartItem{
		{URLslug: "shoe-a", Size: "9", Quantity: "1", Price: 10},
		{URLslug: "shoe-b", Size: "8", Quantity: "2", Price: 20},
	}
	b := []types.CartItem{
		{URLslug: "shoe-b", Size: "8", Quantity: "2", Price: 20},
		{URLslug: "shoe-a", Size: "9", Quantity: "1", Price: 10},
	}

	fa, err := cartFingerprint(a)
	if err != nil {
		t.Fatalf("fingerprint a failed: %v", err)
	}
	fb, err := cartFingerprint(b)
	if err != nil {
		t.Fatalf("fingerprint b failed: %v", err)
	}
	if fa != fb {
		t.Error("the same cart in a different order must produce the same fingerprint")
	}
}

func TestCartFingerprintDistinguishesEqualTotals(t *testing.T) {
	base := []types.CartItem{
		{URLslug: "shoe-a", Size: "9", Quantity: "1", Price: 10},
		{URLslug: "shoe-b", Size: "8", Quantity: "2", Price: 20},
	}

	// Different products, same total (50).
	substituted := []types.CartItem{
		{URLslug: "shoe-c", Size: "9", Quantity: "1", Price: 10},
		{URLslug: "shoe-d", Size: "8", Quantity: "2", Price: 20},
	}

	// Same product and total, different size.
	otherSize := []types.CartItem{
		{URLslug: "shoe-a", Size: "10", Quantity: "1", Price: 10},
		{URLslug: "shoe-b", Size: "8", Quantity: "2", Price: 20},
	}

	// Same total, different quantity/price split.
	otherSplit := []types.CartItem{
		{URLslug: "shoe-a", Size: "9", Quantity: "2", Price: 5},
		{URLslug: "shoe-b", Size: "8", Quantity: "2", Price: 20},
	}

	baseHash, err := cartFingerprint(base)
	if err != nil {
		t.Fatalf("base fingerprint failed: %v", err)
	}

	for name, cart := range map[string][]types.CartItem{
		"substituted products": substituted,
		"different size":       otherSize,
		"different split":      otherSplit,
	} {
		hash, err := cartFingerprint(cart)
		if err != nil {
			t.Fatalf("%s fingerprint failed: %v", name, err)
		}
		if hash == baseHash {
			t.Errorf("%s must not share a fingerprint with the original cart", name)
		}
	}
}

func TestCartFingerprintRejectsAmbiguousEncoding(t *testing.T) {
	cases := [][2][]types.CartItem{
		{
			{{URLslug: "a|b", Size: "1", Quantity: "1", Price: 1}},
			{{URLslug: "a", Size: "b|1", Quantity: "1", Price: 1}},
		},
		{
			{{URLslug: "a\nb", Size: "1", Quantity: "1", Price: 1}},
			{{URLslug: "a", Size: "b\n1", Quantity: "1", Price: 1}},
		},
		{
			{{URLslug: "a:1", Size: "2", Quantity: "1", Price: 1}},
			{{URLslug: "a", Size: "1:2", Quantity: "1", Price: 1}},
		},
		{
			// Different field splits of the same concatenated digits.
			{{URLslug: "a", Size: "1", Quantity: "2", Price: 1}},
			{{URLslug: "a", Size: "12", Quantity: "1", Price: 1}},
		},
	}

	for i, pair := range cases {
		a, err := cartFingerprint(pair[0])
		if err != nil {
			t.Fatalf("case %d: fingerprint a failed: %v", i, err)
		}
		b, err := cartFingerprint(pair[1])
		if err != nil {
			t.Fatalf("case %d: fingerprint b failed: %v", i, err)
		}
		if a == b {
			t.Errorf("case %d: ambiguous field values produced the same fingerprint", i)
		}
	}
}

func TestCartFingerprintRejectsInvalidItems(t *testing.T) {
	cases := []types.CartItem{
		{URLslug: "shoe-a", Size: "9", Quantity: "0", Price: 10},
		{URLslug: "shoe-a", Size: "9", Quantity: "11", Price: 10},
		{URLslug: "shoe-a", Size: "9", Quantity: "x", Price: 10},
		{URLslug: "shoe-a", Size: "9", Quantity: "1", Price: -1},
	}
	for _, item := range cases {
		if _, err := cartFingerprint([]types.CartItem{item}); err == nil {
			t.Errorf("expected an error for cart item %+v", item)
		}
	}
}
