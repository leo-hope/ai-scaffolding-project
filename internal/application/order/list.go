package order

import (
	"context"

	"github.com/your-org/ai-scaffolding-project/internal/application/pagination"
	orderdomain "github.com/your-org/ai-scaffolding-project/internal/domain/order"
)

type ListRequest struct {
	Page     int
	PageSize int
}

type ListResult struct {
	Items      []orderdomain.Order
	Total      int64
	Page       int
	PageSize   int
	TotalPages int
}

// ListService validates bounded pagination before querying the orderRepository.
type ListService struct{ repository orderdomain.Repository }

func NewListService(repository orderdomain.Repository) ListService {
	return ListService{repository: repository}
}

func (s ListService) List(ctx context.Context, request ListRequest) (ListResult, error) {
	if err := pagination.Validate(request.Page, request.PageSize); err != nil {
		return ListResult{}, err
	}
	page, err := s.repository.List(ctx, orderdomain.PageQuery{Page: request.Page, PageSize: request.PageSize})
	if err != nil {
		return ListResult{}, err
	}
	return ListResult{
		Items:      page.Items,
		Total:      page.Total,
		Page:       request.Page,
		PageSize:   request.PageSize,
		TotalPages: int((page.Total + int64(request.PageSize) - 1) / int64(request.PageSize)),
	}, nil
}
