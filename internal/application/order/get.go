package order

import (
	"context"

	orderdomain "github.com/your-org/ai-scaffolding-project/internal/domain/order"
)

// GetService retrieves one order through the domain orderRepository port.
type GetService struct{ repository orderdomain.Repository }

func NewGetService(repository orderdomain.Repository) GetService {
	return GetService{repository: repository}
}

func (s GetService) Get(ctx context.Context, id string) (orderdomain.Order, error) {
	return s.repository.FindByID(ctx, id)
}
