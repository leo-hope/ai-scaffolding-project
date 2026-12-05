// Package mymodulea contains application services for module A.
package mymodulea

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/your-org/ai-scaffolding-project/internal/domain/mymoduleA"
)

type CreateOrderRequest struct{ UserID string }

type CreateOrderService struct{ repository domain.Repository }

func NewCreateOrderService(repository domain.Repository) CreateOrderService {
	return CreateOrderService{repository: repository}
}

func (s CreateOrderService) Execute(ctx context.Context, request CreateOrderRequest) (domain.Order, error) {
	order, err := domain.NewOrder(uuid.NewString(), request.UserID)
	if err != nil {
		return domain.Order{}, err
	}
	return order, s.repository.Save(ctx, order)
}
