package controller

import (
	"context"

	"github.com/your-org/ai-scaffolding-project/internal/adapter/assembler"
	biz "github.com/your-org/ai-scaffolding-project/internal/application/mymoduleA"
)

type GetOrderController struct{ service biz.GetOrderService }

func NewGetOrderController(service biz.GetOrderService) GetOrderController {
	return GetOrderController{service: service}
}

func (c GetOrderController) Handle(ctx context.Context, id string) (assembler.OrderResponse, error) {
	order, err := c.service.Execute(ctx, id)
	if err != nil {
		return assembler.OrderResponse{}, err
	}
	return assembler.ToOrderResponse(order), nil
}
