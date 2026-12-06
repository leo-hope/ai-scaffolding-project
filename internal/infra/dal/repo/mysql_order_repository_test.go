package repo

import (
	"testing"
	"time"

	orderdomain "github.com/your-org/ai-scaffolding-project/internal/domain/order"
)

func TestOrderRecordDomainMapping(t *testing.T) {
	order := orderdomain.Order{
		ID:          "order-1",
		UserID:      "user-1",
		ProductID:   "product-1",
		Title:       "Product",
		ShopID:      "shop-1",
		TotalAmount: 1099,
		Status:      orderdomain.StatusCreated,
		CreatedAt:   time.Date(2026, 12, 5, 1, 2, 3, 0, time.UTC),
		UpdatedAt:   time.Date(2026, 12, 5, 4, 5, 6, 0, time.UTC),
	}

	got := orderRecordFromDomain(order).toDomain()

	if got != order {
		t.Fatalf("domain order = %#v, want %#v", got, order)
	}
}

func TestOrderRecordTableName(t *testing.T) {
	if got, want := (orderRecord{}).TableName(), "orders"; got != want {
		t.Fatalf("table name = %q, want %q", got, want)
	}
}
