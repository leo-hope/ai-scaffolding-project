package controller

import (
	"context"

	"github.com/your-org/ai-scaffolding-project/internal/adapter/assembler"
	orderapp "github.com/your-org/ai-scaffolding-project/internal/application/order"
)

type UpdateOrderController struct{ service orderapp.UpdateService }

func NewUpdateOrderController(service orderapp.UpdateService) UpdateOrderController {
	return UpdateOrderController{service: service}
}

func (c UpdateOrderController) Handle(ctx context.Context, id, userID, productID string) (assembler.OrderResponse, error) {
	order, err := c.service.Execute(ctx, orderapp.UpdateRequest{ID: id, UserID: userID, ProductID: productID})
	if err != nil {
		return assembler.OrderResponse{}, err
	}
	return assembler.ToOrderResponse(order), nil
}
