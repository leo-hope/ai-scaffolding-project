package order

import (
	"math"
	"testing"
)

func TestNew_DerivesRootSnapshotAndTotalFromItems(t *testing.T) {
	created, err := New("order-1", "user-1", []OrderItem{
		{ProductID: "product-1", Title: "First", ShopID: "shop-1", UnitPrice: 100, Quantity: 2},
		{ProductID: "product-2", Title: "Second", ShopID: "shop-2", UnitPrice: 250, Quantity: 1},
	})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	if created.Title != "First" || created.ShopID != "shop-1" || created.TotalAmount != 450 {
		t.Fatalf("order snapshot = %#v, want first item snapshot and total 450", created)
	}
	if created.Items[0].TotalAmount != 200 || created.Items[1].TotalAmount != 250 {
		t.Fatalf("item totals = %#v, want 200 and 250", created.Items)
	}
}

func TestNew_RejectsInvalidItems(t *testing.T) {
	testCases := []struct {
		name  string
		items []OrderItem
	}{
		{name: "empty", items: nil},
		{name: "zero quantity", items: []OrderItem{{ProductID: "product", Title: "Product", ShopID: "shop", UnitPrice: 1}}},
		{name: "overflow", items: []OrderItem{{ProductID: "product", Title: "Product", ShopID: "shop", UnitPrice: math.MaxInt64, Quantity: 2}}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := New("order-1", "user-1", testCase.items); err != ErrInvalidOrder {
				t.Fatalf("New error = %v, want %v", err, ErrInvalidOrder)
			}
		})
	}
}
