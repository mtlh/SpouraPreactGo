package api

import (
	"math"
	"spoura/types"
	"testing"
)

func TestCalculateCartTotals(t *testing.T) {
	tests := []struct {
		name         string
		cart         []types.CartItem
		wantSubtotal float64
		wantPence    int64
		wantCount    int
		wantErr      bool
	}{
		{
			name:         "empty cart",
			wantSubtotal: 0,
			wantPence:    0,
			wantCount:    0,
		},
		{
			name:         "single item with shipping",
			cart:         []types.CartItem{{Price: 10, Quantity: "1"}},
			wantSubtotal: 10,
			wantPence:    1499,
			wantCount:    1,
		},
		{
			name:         "shipping applies exactly at the threshold",
			cart:         []types.CartItem{{Price: 50, Quantity: "1"}},
			wantSubtotal: 50,
			wantPence:    5499,
			wantCount:    1,
		},
		{
			name:         "free shipping above the threshold",
			cart:         []types.CartItem{{Price: 50.01, Quantity: "1"}},
			wantSubtotal: 50.01,
			wantPence:    5001,
			wantCount:    1,
		},
		{
			name:         "quantity is multiplied",
			cart:         []types.CartItem{{Price: 10, Quantity: "10"}},
			wantSubtotal: 100,
			wantPence:    10000,
			wantCount:    10,
		},
		{
			name:         "floating point drift is rounded to pence",
			cart:         []types.CartItem{{Price: 19.99, Quantity: "3"}},
			wantSubtotal: 59.97,
			wantPence:    5997,
			wantCount:    3,
		},
		{
			name:         "subtotal just under the threshold still ships",
			cart:         []types.CartItem{{Price: 16.66, Quantity: "3"}},
			wantSubtotal: 49.98,
			wantPence:    5497,
			wantCount:    3,
		},
		{
			name:    "zero quantity is rejected",
			cart:    []types.CartItem{{Price: 10, Quantity: "0"}},
			wantErr: true,
		},
		{
			name:    "quantity above the cap is rejected",
			cart:    []types.CartItem{{Price: 10, Quantity: "11"}},
			wantErr: true,
		},
		{
			name:    "non numeric quantity is rejected",
			cart:    []types.CartItem{{Price: 10, Quantity: "x"}},
			wantErr: true,
		},
		{
			name:    "negative price is rejected",
			cart:    []types.CartItem{{Price: -1, Quantity: "1"}},
			wantErr: true,
		},
		{
			name:    "NaN price is rejected",
			cart:    []types.CartItem{{Price: math.NaN(), Quantity: "1"}},
			wantErr: true,
		},
		{
			name:    "infinite price is rejected",
			cart:    []types.CartItem{{Price: math.Inf(1), Quantity: "1"}},
			wantErr: true,
		},
		{
			name: "overflowing sum is rejected",
			cart: []types.CartItem{
				{Price: math.MaxFloat64, Quantity: "10"},
				{Price: math.MaxFloat64, Quantity: "10"},
			},
			wantErr: true,
		},
		{
			name:    "finite total beyond the int64 pence range is rejected",
			cart:    []types.CartItem{{Price: 1e17, Quantity: "1"}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			subtotal, pence, count, err := calculateCartTotals(tt.cart)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if math.Abs(subtotal-tt.wantSubtotal) > 1e-9 {
				t.Errorf("subtotal = %v, want %v", subtotal, tt.wantSubtotal)
			}
			if pence != tt.wantPence {
				t.Errorf("pence = %d, want %d", pence, tt.wantPence)
			}
			if count != tt.wantCount {
				t.Errorf("count = %d, want %d", count, tt.wantCount)
			}
		})
	}
}
