package mymodulea

import (
	"context"
	"sort"
	"sync"
	"time"

	productdomain "github.com/your-org/ai-scaffolding-project/internal/domain/product"
)

// MemoryProductRepository is used by HTTP unit tests and local examples.
type MemoryProductRepository struct {
	mu       sync.RWMutex
	products map[string]memoryProduct
}

type memoryProduct struct {
	product   productdomain.Product
	createdAt time.Time
}

var _ productdomain.Repository = (*MemoryProductRepository)(nil)

func NewMemoryProductRepository() *MemoryProductRepository {
	return &MemoryProductRepository{products: make(map[string]memoryProduct)}
}

func (r *MemoryProductRepository) Save(_ context.Context, product productdomain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	product.UpdatedAt = now
	stored, found := r.products[product.ID]
	if !found {
		stored.createdAt = now
		product.CreatedAt = now
	} else {
		product.CreatedAt = stored.product.CreatedAt
	}
	stored.product = product
	r.products[product.ID] = stored
	return nil
}

func (r *MemoryProductRepository) FindByID(_ context.Context, id string) (productdomain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	stored, found := r.products[id]
	if !found {
		return productdomain.Product{}, productdomain.ErrProductNotFound
	}
	return stored.product, nil
}

func (r *MemoryProductRepository) List(_ context.Context, query productdomain.PageQuery) (productdomain.Page, error) {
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
		return productdomain.Page{Items: []productdomain.Product{}, Total: int64(len(products))}, nil
	}
	end := offset + query.PageSize
	if end > len(products) {
		end = len(products)
	}
	items := make([]productdomain.Product, 0, end-offset)
	for _, product := range products[offset:end] {
		items = append(items, product.product)
	}
	return productdomain.Page{Items: items, Total: int64(len(products))}, nil
}
