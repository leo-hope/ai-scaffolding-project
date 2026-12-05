package mymodulea

import (
	"context"
	"errors"

	orderdomain "github.com/your-org/ai-scaffolding-project/internal/domain/order"
)

const (
	DefaultOrderPage     = 1
	DefaultOrderPageSize = 10
	MaxOrderPage         = 1000
	MaxOrderPageSize     = 50
)

var (
	ErrOrderPageOutOfRange     = errors.New("page must be between 1 and 1000")
	ErrOrderPageSizeOutOfRange = errors.New("pageSize must be between 1 and 50")
)

type ListOrdersRequest struct {
	Page     int
	PageSize int
}

type ListOrdersResult struct {
	Items      []orderdomain.Order
	Total      int64
	Page       int
	PageSize   int
	TotalPages int
}

// ListOrdersService validates bounded pagination before querying the repository.
type ListOrdersService struct{ repository orderdomain.Repository }

func NewListOrdersService(repository orderdomain.Repository) ListOrdersService {
	return ListOrdersService{repository: repository}
}

func (s ListOrdersService) Execute(ctx context.Context, request ListOrdersRequest) (ListOrdersResult, error) {
	if request.Page < 1 || request.Page > MaxOrderPage {
		return ListOrdersResult{}, ErrOrderPageOutOfRange
	}
	if request.PageSize < 1 || request.PageSize > MaxOrderPageSize {
		return ListOrdersResult{}, ErrOrderPageSizeOutOfRange
	}

	page, err := s.repository.List(ctx, orderdomain.PageQuery{Page: request.Page, PageSize: request.PageSize})
	if err != nil {
		return ListOrdersResult{}, err
	}
	return ListOrdersResult{
		Items:      page.Items,
		Total:      page.Total,
		Page:       request.Page,
		PageSize:   request.PageSize,
		TotalPages: int((page.Total + int64(request.PageSize) - 1) / int64(request.PageSize)),
	}, nil
}
