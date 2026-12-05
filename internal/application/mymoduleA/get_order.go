package mymodulea

import (
	"context"

	domain "github.com/your-org/ai-scaffolding-project/internal/domain/mymoduleA"
)

// GetOrderService retrieves one order through the domain repository port.
type GetOrderService struct{ repository domain.Repository }

func NewGetOrderService(repository domain.Repository) GetOrderService {
	return GetOrderService{repository: repository}
}

func (s GetOrderService) Execute(ctx context.Context, id string) (domain.Order, error) {
	return s.repository.FindByID(ctx, id)
}
