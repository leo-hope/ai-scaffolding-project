package repo

import (
	"reflect"
	"testing"
	"time"

	orderdomain "github.com/your-org/ai-scaffolding-project/internal/domain/order"
)

func TestOrderRecordDomainMapping(t *testing.T) {
	order := orderdomain.Order{
		ID:          "order-1",
		UserID:      "user-1",
		Title:       "Product",
		ShopID:      "shop-1",
		TotalAmount: 1099,
		Status:      orderdomain.StatusCreated,
		Items: []orderdomain.OrderItem{{
			ProductID: "product-1", Title: "Product", ShopID: "shop-1", UnitPrice: 1099, Quantity: 1, TotalAmount: 1099,
		}},
		CreatedAt: time.Date(2026, 12, 5, 1, 2, 3, 0, time.UTC),
		UpdatedAt: time.Date(2026, 12, 5, 4, 5, 6, 0, time.UTC),
	}

	got := orderRecordFromDomain(order).toDomain(order.Items)

	if !reflect.DeepEqual(got, order) {
		t.Fatalf("domain order = %#v, want %#v", got, order)
	}
}

func TestOrderItemRecordDomainMapping(t *testing.T) {
	item := orderdomain.OrderItem{ID: 42, ProductID: "product-1", Title: "Product", ShopID: "shop-1", UnitPrice: 1099, Quantity: 2, TotalAmount: 2198, CreatedAt: time.Date(2026, 12, 5, 1, 2, 3, 0, time.UTC), UpdatedAt: time.Date(2026, 12, 5, 4, 5, 6, 0, time.UTC)}
	record := orderItemRecord{ID: item.ID, OrderID: "order-1", ProductID: item.ProductID, Title: item.Title, ShopID: item.ShopID, UnitPrice: item.UnitPrice, Quantity: item.Quantity, TotalAmount: item.TotalAmount, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
	if got := record.toDomain(); !reflect.DeepEqual(got, item) {
		t.Fatalf("domain item = %#v, want %#v", got, item)
	}
	if created := orderItemRecordsFromDomain("order-1", []orderdomain.OrderItem{item})[0]; created.ID != 0 {
		t.Fatalf("new record id = %d, want database-generated zero value", created.ID)
	}
	if got, want := (orderItemRecord{}).TableName(), "order_items"; got != want {
		t.Fatalf("table name = %q, want %q", got, want)
	}
}

func TestOrderRecordTableName(t *testing.T) {
	if got, want := (orderRecord{}).TableName(), "orders"; got != want {
		t.Fatalf("table name = %q, want %q", got, want)
	}
}
