// Package dubbo contains Dubbo-facing service adapters.
package dubbo

import (
	"context"

	orderapp "github.com/your-org/ai-scaffolding-project/internal/application/order"
)

type OrderService struct{ service orderapp.CreateService }

func (s OrderService) Create(ctx context.Context, userID string) (string, error) {
	order, err := s.service.Execute(ctx, orderapp.CreateRequest{UserID: userID})
	return order.ID, err
}
