// Package product contains application services for products.
package product

import (
	"context"

	"github.com/google/uuid"
	"github.com/your-org/ai-scaffolding-project/internal/application/pagination"
	productdomain "github.com/your-org/ai-scaffolding-project/internal/domain/product"
)

type CreateRequest struct {
	ShopID string
	Name   string
	Price  int64
	Status productdomain.Status
}

type UpdateRequest struct {
	ID     string
	Name   string
	Price  int64
	Status productdomain.Status
}

type ListRequest struct {
	Page     int
	PageSize int
}

type ListResult struct {
	Items      []productdomain.Product
	Total      int64
	Page       int
	PageSize   int
	TotalPages int
}

type Service struct{ repository productdomain.Repository }

func NewService(repository productdomain.Repository) Service {
	return Service{repository: repository}
}

func (s Service) Create(ctx context.Context, request CreateRequest) (productdomain.Product, error) {
	created, err := productdomain.New(uuid.NewString(), request.ShopID, request.Name, request.Price, request.Status)
	if err != nil {
		return productdomain.Product{}, err
	}
	if err := s.repository.Save(ctx, created); err != nil {
		return productdomain.Product{}, err
	}
	return s.repository.FindByID(ctx, created.ID)
}

func (s Service) Get(ctx context.Context, id string) (productdomain.Product, error) {
	return s.repository.FindByID(ctx, id)
}

func (s Service) Update(ctx context.Context, request UpdateRequest) (productdomain.Product, error) {
	existing, err := s.repository.FindByID(ctx, request.ID)
	if err != nil {
		return productdomain.Product{}, err
	}
	updated, err := existing.WithAttributes(request.Name, request.Price, request.Status)
	if err != nil {
		return productdomain.Product{}, err
	}
	if err := s.repository.Save(ctx, updated); err != nil {
		return productdomain.Product{}, err
	}
	return s.repository.FindByID(ctx, updated.ID)
}

func (s Service) Disable(ctx context.Context, id string) error {
	product, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return err
	}
	return s.repository.Save(ctx, product.Disable())
}

func (s Service) List(ctx context.Context, request ListRequest) (ListResult, error) {
	if err := pagination.Validate(request.Page, request.PageSize); err != nil {
		return ListResult{}, err
	}
	page, err := s.repository.List(ctx, productdomain.PageQuery{Page: request.Page, PageSize: request.PageSize})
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
