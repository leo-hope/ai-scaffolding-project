// Package controller contains HTTP-oriented request handlers.
package controller

import (
	"context"

	"github.com/your-org/ai-scaffolding-project/internal/adapter/assembler"
	application "github.com/your-org/ai-scaffolding-project/internal/application/mymoduleA"
)

type CreateOrderController struct {
	service application.CreateOrderService
}

func NewCreateOrderController(service application.CreateOrderService) CreateOrderController {
	return CreateOrderController{service: service}
}

func (c CreateOrderController) Handle(ctx context.Context, userID, productID string) (assembler.OrderResponse, error) {
	order, err := c.service.Execute(ctx, application.CreateOrderRequest{UserID: userID, ProductID: productID})
	if err != nil {
		return assembler.OrderResponse{}, err
	}
	return assembler.ToOrderResponse(order), nil
}
