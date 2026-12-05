package mymodulea

import (
	"context"

	"github.com/google/uuid"
	productdomain "github.com/your-org/ai-scaffolding-project/internal/domain/product"
)

type CreateProductRequest struct {
	Name   string
	Price  int64
	Status productdomain.Status
}

type UpdateProductRequest struct {
	ID     string
	Name   string
	Price  int64
	Status productdomain.Status
}

type ListProductsRequest struct {
	Page     int
	PageSize int
}

type ListProductsResult struct {
	Items      []productdomain.Product
	Total      int64
	Page       int
	PageSize   int
	TotalPages int
}

type ProductService struct{ repository productdomain.Repository }

func NewProductService(repository productdomain.Repository) ProductService {
	return ProductService{repository: repository}
}

func (s ProductService) Create(ctx context.Context, request CreateProductRequest) (productdomain.Product, error) {
	created, err := productdomain.New(uuid.NewString(), request.Name, request.Price, request.Status)
	if err != nil {
		return productdomain.Product{}, err
	}
	if err := s.repository.Save(ctx, created); err != nil {
		return productdomain.Product{}, err
	}
	return s.repository.FindByID(ctx, created.ID)
}

func (s ProductService) Get(ctx context.Context, id string) (productdomain.Product, error) {
	return s.repository.FindByID(ctx, id)
}

func (s ProductService) Update(ctx context.Context, request UpdateProductRequest) (productdomain.Product, error) {
	product, err := s.repository.FindByID(ctx, request.ID)
	if err != nil {
		return productdomain.Product{}, err
	}
	updated, err := product.WithAttributes(request.Name, request.Price, request.Status)
	if err != nil {
		return productdomain.Product{}, err
	}
	if err := s.repository.Save(ctx, updated); err != nil {
		return productdomain.Product{}, err
	}
	return s.repository.FindByID(ctx, updated.ID)
}

func (s ProductService) Disable(ctx context.Context, id string) error {
	product, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return err
	}
	return s.repository.Save(ctx, product.Disable())
}

func (s ProductService) List(ctx context.Context, request ListProductsRequest) (ListProductsResult, error) {
	if request.Page < 1 || request.Page > MaxOrderPage {
		return ListProductsResult{}, ErrOrderPageOutOfRange
	}
	if request.PageSize < 1 || request.PageSize > MaxOrderPageSize {
		return ListProductsResult{}, ErrOrderPageSizeOutOfRange
	}
	page, err := s.repository.List(ctx, productdomain.PageQuery{Page: request.Page, PageSize: request.PageSize})
	if err != nil {
		return ListProductsResult{}, err
	}
	return ListProductsResult{
		Items:      page.Items,
		Total:      page.Total,
		Page:       request.Page,
		PageSize:   request.PageSize,
		TotalPages: int((page.Total + int64(request.PageSize) - 1) / int64(request.PageSize)),
	}, nil
}

func requireEnabledProduct(ctx context.Context, repository productdomain.Repository, productID string) error {
	found, err := repository.FindByID(ctx, productID)
	if err != nil {
		return err
	}
	if !found.IsEnabled() {
		return productdomain.ErrProductDisabled
	}
	return nil
}
