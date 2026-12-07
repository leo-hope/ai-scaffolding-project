// Package dubbo contains Dubbo-facing service adapters.
package dubbo

import (
	"context"

	orderapp "github.com/your-org/ai-scaffolding-project/internal/application/order"
)

type OrderService struct{ service orderapp.CreateService }

func (s OrderService) Create(ctx context.Context, userID, productID string, quantity int64) (string, error) {
	order, err := s.service.Create(ctx, orderapp.CreateRequest{UserID: userID, Items: []orderapp.ItemRequest{{ProductID: productID, Quantity: quantity}}})
	return order.ID, err
}
