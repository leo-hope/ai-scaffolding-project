// Package grpc holds implementations of generated gRPC service contracts.
package grpc

import (
	"context"

	orderapp "github.com/your-org/ai-scaffolding-project/internal/application/order"
)

// CreateOrder demonstrates the method body that a generated gRPC server delegates to.
func CreateOrder(ctx context.Context, service orderapp.CreateService, userID string) (string, error) {
	order, err := service.Execute(ctx, orderapp.CreateRequest{UserID: userID})
	return order.ID, err
}
