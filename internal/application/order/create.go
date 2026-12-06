// Package order contains application services for orders.
package order

import (
	"context"

	"github.com/google/uuid"
	orderdomain "github.com/your-org/ai-scaffolding-project/internal/domain/order"
	productdomain "github.com/your-org/ai-scaffolding-project/internal/domain/product"
)

type CreateRequest struct {
	UserID    string
	ProductID string
}

type CreateService struct {
	repository        orderdomain.Repository
	productRepository productdomain.Repository
}

func NewCreateService(repository orderdomain.Repository, productRepository productdomain.Repository) CreateService {
	return CreateService{repository: repository, productRepository: productRepository}
}

func (s CreateService) Create(ctx context.Context, request CreateRequest) (orderdomain.Order, error) {
	product, err := requireEnabledProduct(ctx, s.productRepository, request.ProductID)
	if err != nil {
		return orderdomain.Order{}, err
	}
	created, err := orderdomain.New(uuid.NewString(), request.UserID, request.ProductID, product.Name, product.ShopID, product.Price)
	if err != nil {
		return orderdomain.Order{}, err
	}
	if err := s.repository.Save(ctx, created); err != nil {
		return orderdomain.Order{}, err
	}
	return s.repository.FindByID(ctx, created.ID)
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
