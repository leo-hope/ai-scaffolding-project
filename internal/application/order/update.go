package order

import (
	"context"

	orderdomain "github.com/your-org/ai-scaffolding-project/internal/domain/order"
	productdomain "github.com/your-org/ai-scaffolding-project/internal/domain/product"
)

type UpdateRequest struct {
	ID        string
	UserID    string
	ProductID string
}

// UpdateService updates the fields that the order domain allows clients to modify.
type UpdateService struct {
	repository        orderdomain.Repository
	productRepository productdomain.Repository
}

func NewUpdateService(repository orderdomain.Repository, productRepository productdomain.Repository) UpdateService {
	return UpdateService{repository: repository, productRepository: productRepository}
}

func (s UpdateService) Execute(ctx context.Context, request UpdateRequest) (orderdomain.Order, error) {
	existing, err := s.repository.FindByID(ctx, request.ID)
	if err != nil {
		return orderdomain.Order{}, err
	}
	if err := requireEnabledProduct(ctx, s.productRepository, request.ProductID); err != nil {
		return orderdomain.Order{}, err
	}
	updated, err := existing.WithAttributes(request.UserID, request.ProductID)
	if err != nil {
		return orderdomain.Order{}, err
	}
	if err := s.repository.Save(ctx, updated); err != nil {
		return orderdomain.Order{}, err
	}
	return s.repository.FindByID(ctx, updated.ID)
}
