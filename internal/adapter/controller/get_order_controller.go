package controller

import (
	"context"

	"github.com/your-org/ai-scaffolding-project/internal/adapter/assembler"
	orderapp "github.com/your-org/ai-scaffolding-project/internal/application/order"
)

type GetOrderController struct{ service orderapp.GetService }

func NewGetOrderController(service orderapp.GetService) GetOrderController {
	return GetOrderController{service: service}
}

func (c GetOrderController) Handle(ctx context.Context, id string) (assembler.OrderResponse, error) {
	order, err := c.service.Execute(ctx, id)
	if err != nil {
		return assembler.OrderResponse{}, err
	}
	return assembler.ToOrderResponse(order), nil
}
