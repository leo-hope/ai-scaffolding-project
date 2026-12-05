package mymodulea

import (
	"context"

	domain "github.com/your-org/ai-scaffolding-project/internal/domain/mymoduleA"
)

type UpdateOrderRequest struct {
	ID     string
	UserID string
}

// UpdateOrderService updates the fields that the order domain allows clients to modify.
type UpdateOrderService struct{ repository domain.Repository }

func NewUpdateOrderService(repository domain.Repository) UpdateOrderService {
	return UpdateOrderService{repository: repository}
}

func (s UpdateOrderService) Execute(ctx context.Context, request UpdateOrderRequest) (domain.Order, error) {
	order, err := s.repository.FindByID(ctx, request.ID)
	if err != nil {
		return domain.Order{}, err
	}
	updated, err := order.WithUserID(request.UserID)
	if err != nil {
		return domain.Order{}, err
	}
	return updated, s.repository.Save(ctx, updated)
}
