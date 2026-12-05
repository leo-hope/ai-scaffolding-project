// Package controller contains HTTP-oriented request handlers.
package controller

import (
	"context"

	"github.com/your-org/ai-scaffolding-project/internal/adapter/assembler"
	orderapp "github.com/your-org/ai-scaffolding-project/internal/application/order"
)

type CreateOrderController struct {
	service orderapp.CreateService
}

func NewCreateOrderController(service orderapp.CreateService) CreateOrderController {
	return CreateOrderController{service: service}
}

func (c CreateOrderController) Handle(ctx context.Context, userID, productID string) (assembler.OrderResponse, error) {
	order, err := c.service.Execute(ctx, orderapp.CreateRequest{UserID: userID, ProductID: productID})
	if err != nil {
		return assembler.OrderResponse{}, err
	}
	return assembler.ToOrderResponse(order), nil
}
