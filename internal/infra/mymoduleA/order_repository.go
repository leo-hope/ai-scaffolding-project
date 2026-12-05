// Package mymodulea contains infrastructure implementations for module A.
package mymodulea

import (
	"context"
	"sync"

	domain "github.com/your-org/ai-scaffolding-project/internal/domain/mymoduleA"
)

// MemoryOrderRepository is a replaceable example; use a database-backed repository in production.
type MemoryOrderRepository struct {
	mu     sync.RWMutex
	orders map[string]domain.Order
}

func NewMemoryOrderRepository() *MemoryOrderRepository {
	return &MemoryOrderRepository{orders: make(map[string]domain.Order)}
}

func (r *MemoryOrderRepository) Save(_ context.Context, order domain.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.orders[order.ID] = order
	return nil
}

func (r *MemoryOrderRepository) FindByID(_ context.Context, id string) (domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	order, found := r.orders[id]
	if !found {
		return domain.Order{}, domain.ErrOrderNotFound
	}
	return order, nil
}
