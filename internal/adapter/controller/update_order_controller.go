package controller

import (
	"context"

	"github.com/your-org/ai-scaffolding-project/internal/adapter/assembler"
	biz "github.com/your-org/ai-scaffolding-project/internal/application/mymoduleA"
)

type UpdateOrderController struct{ service biz.UpdateOrderService }

func NewUpdateOrderController(service biz.UpdateOrderService) UpdateOrderController {
	return UpdateOrderController{service: service}
}

func (c UpdateOrderController) Handle(ctx context.Context, id, userID, productID string) (assembler.OrderResponse, error) {
	order, err := c.service.Execute(ctx, biz.UpdateOrderRequest{ID: id, UserID: userID, ProductID: productID})
	if err != nil {
		return assembler.OrderResponse{}, err
	}
	return assembler.ToOrderResponse(order), nil
}
