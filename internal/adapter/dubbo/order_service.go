// Package dubbo contains Dubbo-facing service adapters.
package dubbo

import (
	"context"

	biz "github.com/your-org/ai-scaffolding-project/internal/application/mymoduleA"
)

type OrderService struct{ service biz.CreateOrderService }

func (s OrderService) Create(ctx context.Context, userID string) (string, error) {
	order, err := s.service.Execute(ctx, biz.CreateOrderRequest{UserID: userID})
	return order.ID, err
}
