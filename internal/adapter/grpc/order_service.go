// Package grpc holds implementations of generated gRPC service contracts.
package grpc

import (
	"context"

	biz "github.com/your-org/ai-scaffolding-project/internal/application/mymoduleA"
)

// CreateOrder demonstrates the method body that a generated gRPC server delegates to.
func CreateOrder(ctx context.Context, service biz.CreateOrderService, userID string) (string, error) {
	order, err := service.Execute(ctx, biz.CreateOrderRequest{UserID: userID})
	return order.ID, err
}
