// Package controller contains HTTP-oriented request handlers.
package controller

import (
	"context"

	"github.com/your-org/ai-scaffolding-project/internal/adapter/assembler"
	biz "github.com/your-org/ai-scaffolding-project/internal/biz/mymoduleA"
)

type CreateOrderController struct{ service biz.CreateOrderService }

func NewCreateOrderController(service biz.CreateOrderService) CreateOrderController {
	return CreateOrderController{service: service}
}

func (c CreateOrderController) Handle(ctx context.Context, userID string) (assembler.OrderResponse, error) {
	order, err := c.service.Execute(ctx, biz.CreateOrderRequest{UserID: userID})
	if err != nil {
		return assembler.OrderResponse{}, err
	}
	return assembler.ToOrderResponse(order), nil
}
