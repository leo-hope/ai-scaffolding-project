package controller

import (
	"context"

	"github.com/your-org/ai-scaffolding-project/internal/adapter/assembler"
	biz "github.com/your-org/ai-scaffolding-project/internal/application/mymoduleA"
)

type ListOrdersController struct{ service biz.ListOrdersService }

func NewListOrdersController(service biz.ListOrdersService) ListOrdersController {
	return ListOrdersController{service: service}
}

func (c ListOrdersController) Handle(ctx context.Context, request biz.ListOrdersRequest) (assembler.OrderPageResponse, error) {
	result, err := c.service.Execute(ctx, request)
	if err != nil {
		return assembler.OrderPageResponse{}, err
	}
	return assembler.ToOrderPageResponse(result.Items, result.Total, result.Page, result.PageSize, result.TotalPages), nil
}
