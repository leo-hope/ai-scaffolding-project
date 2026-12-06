// Package grpc holds implementations of generated gRPC service contracts.
package grpc

import (
	"context"

	orderapp "github.com/your-org/ai-scaffolding-project/internal/application/order"
)

// CreateOrder demonstrates the method body that a generated gRPC server delegates to.
func CreateOrder(ctx context.Context, service orderapp.CreateService, userID, productID string, quantity int64) (string, error) {
	order, err := service.Create(ctx, orderapp.CreateRequest{UserID: userID, Items: []orderapp.ItemRequest{{ProductID: productID, Quantity: quantity}}})
	return order.ID, err
}
