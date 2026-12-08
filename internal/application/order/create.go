// Package order contains application services for orders.
package order

import (
	"context"
	"log"
	"strings"

	"github.com/google/uuid"
	orderdomain "github.com/your-org/ai-scaffolding-project/internal/domain/order"
	productdomain "github.com/your-org/ai-scaffolding-project/internal/domain/product"
)

type CreateRequest struct {
	UserID string
	Items  []ItemRequest
}

// ItemRequest identifies a product and the number of units ordered.
type ItemRequest struct {
	ProductID string
	Quantity  int64
}

type CreateService struct {
	repository        orderdomain.Repository
	productRepository productdomain.Repository
}

func NewCreateService(repository orderdomain.Repository, productRepository productdomain.Repository) CreateService {
	return CreateService{repository: repository, productRepository: productRepository}
}

func (s CreateService) Create(ctx context.Context, request CreateRequest) (orderdomain.Order, error) {
	log.Printf("Create Order start, %+v", request)

	items, err := resolveOrderItems(ctx, s.productRepository, request.Items)
	if err != nil {
		return orderdomain.Order{}, err
	}
	created, err := orderdomain.New(uuid.NewString(), strings.TrimSpace(request.UserID), items)
	if err != nil {
		return orderdomain.Order{}, err
	}
	if err := s.repository.Save(ctx, created); err != nil {
		return orderdomain.Order{}, err
	}
	log.Printf("Create Order end")
	return s.repository.FindByID(ctx, created.ID)
}

func resolveOrderItems(ctx context.Context, repository productdomain.Repository, requests []ItemRequest) ([]orderdomain.OrderItem, error) {
	items := make([]orderdomain.OrderItem, 0, len(requests))
	for _, request := range requests {
		if request.Quantity <= 0 {
			return nil, orderdomain.ErrInvalidOrder
		}
		product, err := requireEnabledProduct(ctx, repository, strings.TrimSpace(request.ProductID))
		if err != nil {
			return nil, err
		}
		items = append(items, orderdomain.OrderItem{ProductID: product.ID, Title: product.Name, ShopID: product.ShopID, UnitPrice: product.Price, Quantity: request.Quantity})
	}
	return items, nil
}

func requireEnabledProduct(ctx context.Context, repository productdomain.Repository, productID string) (productdomain.Product, error) {
	found, err := repository.FindByID(ctx, productID)
	if err != nil {
		return productdomain.Product{}, err
	}
	if !found.IsEnabled() {
		return productdomain.Product{}, productdomain.ErrProductDisabled
	}
	return found, nil
}
