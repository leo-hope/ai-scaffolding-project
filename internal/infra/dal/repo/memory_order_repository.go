// Package mymodulea contains infrastructure implementations for module A.
package repo

import (
	"context"
	"sort"
	"sync"
	"time"

	orderdomain "github.com/your-org/ai-scaffolding-project/internal/domain/order"
)

// MemoryOrderRepository is a replaceable example; use a database-backed repository in production.
type MemoryOrderRepository struct {
	mu         sync.RWMutex
	orders     map[string]memoryOrder
	nextItemID int64
}

type memoryOrder struct {
	order     orderdomain.Order
	createdAt time.Time
}

func NewMemoryOrderRepository() *MemoryOrderRepository {
	return &MemoryOrderRepository{orders: make(map[string]memoryOrder)}
}

func (r *MemoryOrderRepository) Save(_ context.Context, order orderdomain.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	order.UpdatedAt = now
	stored, found := r.orders[order.ID]
	if !found {
		stored.createdAt = now
		order.CreatedAt = now
	} else {
		order.CreatedAt = stored.order.CreatedAt
	}
	for index := range order.Items {
		if order.Items[index].ID == 0 {
			r.nextItemID++
			order.Items[index].ID = r.nextItemID
		}
		if order.Items[index].ID > r.nextItemID {
			r.nextItemID = order.Items[index].ID
		}
		order.Items[index].CreatedAt = now
		order.Items[index].UpdatedAt = now
	}
	stored.order = order
	r.orders[order.ID] = stored
	return nil
}

func (r *MemoryOrderRepository) FindByID(_ context.Context, id string) (orderdomain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	stored, found := r.orders[id]
	if !found {
		return orderdomain.Order{}, orderdomain.ErrOrderNotFound
	}
	return stored.order, nil
}

func (r *MemoryOrderRepository) List(_ context.Context, query orderdomain.PageQuery) (orderdomain.Page, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	orders := make([]memoryOrder, 0, len(r.orders))
	for _, order := range r.orders {
		orders = append(orders, order)
	}
	sort.Slice(orders, func(i, j int) bool {
		if orders[i].createdAt.Equal(orders[j].createdAt) {
			return orders[i].order.ID > orders[j].order.ID
		}
		return orders[i].createdAt.After(orders[j].createdAt)
	})

	offset := (query.Page - 1) * query.PageSize
	if offset >= len(orders) {
		return orderdomain.Page{Items: []orderdomain.Order{}, Total: int64(len(orders))}, nil
	}
	end := offset + query.PageSize
	if end > len(orders) {
		end = len(orders)
	}
	items := make([]orderdomain.Order, 0, end-offset)
	for _, order := range orders[offset:end] {
		items = append(items, order.order)
	}
	return orderdomain.Page{Items: items, Total: int64(len(orders))}, nil
}
