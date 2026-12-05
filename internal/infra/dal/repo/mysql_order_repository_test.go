package repo

import (
	"testing"

	domain "github.com/your-org/ai-scaffolding-project/internal/domain/mymoduleA"
)

func TestOrderRecordDomainMapping(t *testing.T) {
	order := domain.Order{ID: "order-1", UserID: "user-1", ProductID: "product-1", Status: domain.StatusCreated}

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
