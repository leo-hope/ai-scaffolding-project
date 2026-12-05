// Package mymodulea contains application services for module A.
package mymodulea

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/your-org/ai-scaffolding-project/internal/domain/mymoduleA"
)

type CreateOrderRequest struct {
	UserID    string
	ProductID string
}

type CreateOrderService struct {
	repository        domain.Repository
	productRepository domain.ProductRepository
}

func NewCreateOrderService(repository domain.Repository, productRepository domain.ProductRepository) CreateOrderService {
	return CreateOrderService{repository: repository, productRepository: productRepository}
}

func (s CreateOrderService) Execute(ctx context.Context, request CreateOrderRequest) (domain.Order, error) {
	if err := requireEnabledProduct(ctx, s.productRepository, request.ProductID); err != nil {
		return domain.Order{}, err
	}
	order, err := domain.NewOrder(uuid.NewString(), request.UserID, request.ProductID)
	if err != nil {
		return domain.Order{}, err
	}
	if err := s.repository.Save(ctx, order); err != nil {
		return domain.Order{}, err
	}
	return s.repository.FindByID(ctx, order.ID)
}
