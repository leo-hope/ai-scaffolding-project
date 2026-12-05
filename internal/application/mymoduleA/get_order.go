package mymodulea

import (
	"context"

	orderdomain "github.com/your-org/ai-scaffolding-project/internal/domain/order"
)

// GetOrderService retrieves one order through the domain repository port.
type GetOrderService struct{ repository orderdomain.Repository }

func NewGetOrderService(repository orderdomain.Repository) GetOrderService {
	return GetOrderService{repository: repository}
}

func (s GetOrderService) Execute(ctx context.Context, id string) (orderdomain.Order, error) {
	return s.repository.FindByID(ctx, id)
}
