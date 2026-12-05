package mymodulea

import (
	"context"

	domain "github.com/your-org/ai-scaffolding-project/internal/domain/mymoduleA"
)

type UpdateOrderRequest struct {
	ID        string
	UserID    string
	ProductID string
}

// UpdateOrderService updates the fields that the order domain allows clients to modify.
type UpdateOrderService struct {
	repository        domain.Repository
	productRepository domain.ProductRepository
}

func NewUpdateOrderService(repository domain.Repository, productRepository domain.ProductRepository) UpdateOrderService {
	return UpdateOrderService{repository: repository, productRepository: productRepository}
}

func (s UpdateOrderService) Execute(ctx context.Context, request UpdateOrderRequest) (domain.Order, error) {
	order, err := s.repository.FindByID(ctx, request.ID)
	if err != nil {
		return domain.Order{}, err
	}
	if err := requireEnabledProduct(ctx, s.productRepository, request.ProductID); err != nil {
		return domain.Order{}, err
	}
	updated, err := order.WithAttributes(request.UserID, request.ProductID)
	if err != nil {
		return domain.Order{}, err
	}
	if err := s.repository.Save(ctx, updated); err != nil {
		return domain.Order{}, err
	}
	return s.repository.FindByID(ctx, updated.ID)
}
