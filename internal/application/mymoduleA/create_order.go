// Package mymodulea contains application services for module A.
package mymodulea

import (
	"context"

	"github.com/google/uuid"
	orderdomain "github.com/your-org/ai-scaffolding-project/internal/domain/order"
	productdomain "github.com/your-org/ai-scaffolding-project/internal/domain/product"
)

type CreateOrderRequest struct {
	UserID    string
	ProductID string
}

type CreateOrderService struct {
	repository        orderdomain.Repository
	productRepository productdomain.Repository
}

func NewCreateOrderService(repository orderdomain.Repository, productRepository productdomain.Repository) CreateOrderService {
	return CreateOrderService{repository: repository, productRepository: productRepository}
}

func (s CreateOrderService) Execute(ctx context.Context, request CreateOrderRequest) (orderdomain.Order, error) {
	if err := requireEnabledProduct(ctx, s.productRepository, request.ProductID); err != nil {
		return orderdomain.Order{}, err
	}
	created, err := orderdomain.New(uuid.NewString(), request.UserID, request.ProductID)
	if err != nil {
		return orderdomain.Order{}, err
	}
	if err := s.repository.Save(ctx, created); err != nil {
		return orderdomain.Order{}, err
	}
	return s.repository.FindByID(ctx, created.ID)
}
