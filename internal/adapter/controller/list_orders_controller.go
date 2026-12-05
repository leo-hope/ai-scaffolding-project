package controller

import (
	"context"

	"github.com/your-org/ai-scaffolding-project/internal/adapter/assembler"
	orderapp "github.com/your-org/ai-scaffolding-project/internal/application/order"
)

type ListOrdersController struct{ service orderapp.ListService }

func NewListOrdersController(service orderapp.ListService) ListOrdersController {
	return ListOrdersController{service: service}
}

func (c ListOrdersController) Handle(ctx context.Context, request orderapp.ListRequest) (assembler.OrderPageResponse, error) {
	result, err := c.service.Execute(ctx, request)
	if err != nil {
		return assembler.OrderPageResponse{}, err
	}
	return assembler.ToOrderPageResponse(result.Items, result.Total, result.Page, result.PageSize, result.TotalPages), nil
}
