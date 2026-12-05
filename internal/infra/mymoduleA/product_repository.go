package mymodulea

import (
	"context"
	"sort"
	"sync"
	"time"

	domain "github.com/your-org/ai-scaffolding-project/internal/domain/mymoduleA"
)

// MemoryProductRepository is used by HTTP unit tests and local examples.
type MemoryProductRepository struct {
	mu       sync.RWMutex
	products map[string]memoryProduct
}

type memoryProduct struct {
	product   domain.Product
	createdAt time.Time
}

var _ domain.ProductRepository = (*MemoryProductRepository)(nil)

func NewMemoryProductRepository() *MemoryProductRepository {
	return &MemoryProductRepository{products: make(map[string]memoryProduct)}
}

func (r *MemoryProductRepository) Save(_ context.Context, product domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	product.UpdatedAt = time.Now().UTC()
	stored, found := r.products[product.ID]
	if !found {
		stored.createdAt = time.Now().UTC()
	}
	stored.product = product
	r.products[product.ID] = stored
	return nil
}

func (r *MemoryProductRepository) FindByID(_ context.Context, id string) (domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	stored, found := r.products[id]
	if !found {
		return domain.Product{}, domain.ErrProductNotFound
	}
	return stored.product, nil
}

func (r *MemoryProductRepository) List(_ context.Context, query domain.PageQuery) (domain.ProductPage, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	products := make([]memoryProduct, 0, len(r.products))
	for _, product := range r.products {
		products = append(products, product)
	}
	sort.Slice(products, func(i, j int) bool {
		if products[i].createdAt.Equal(products[j].createdAt) {
			return products[i].product.ID > products[j].product.ID
		}
		return products[i].createdAt.After(products[j].createdAt)
	})
	offset := (query.Page - 1) * query.PageSize
	if offset >= len(products) {
		return domain.ProductPage{Items: []domain.Product{}, Total: int64(len(products))}, nil
	}
	end := offset + query.PageSize
	if end > len(products) {
		end = len(products)
	}
	items := make([]domain.Product, 0, end-offset)
	for _, product := range products[offset:end] {
		items = append(items, product.product)
	}
	return domain.ProductPage{Items: items, Total: int64(len(products))}, nil
}
