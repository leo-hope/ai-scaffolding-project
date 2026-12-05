package assembler

import (
	"time"

	domain "github.com/your-org/ai-scaffolding-project/internal/domain/mymoduleA"
)

type ProductResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Price     int64     `json:"price"`
	Status    string    `json:"status"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type ProductPageResponse struct {
	Items      []ProductResponse `json:"items"`
	Total      int64             `json:"total"`
	Page       int               `json:"page"`
	PageSize   int               `json:"pageSize"`
	TotalPages int               `json:"totalPages"`
}

func ToProductResponse(product domain.Product) ProductResponse {
	return ProductResponse{ID: product.ID, Name: product.Name, Price: product.Price, Status: string(product.Status), UpdatedAt: product.UpdatedAt}
}

func ToProductPageResponse(products []domain.Product, total int64, page, pageSize, totalPages int) ProductPageResponse {
	items := make([]ProductResponse, 0, len(products))
	for _, product := range products {
		items = append(items, ToProductResponse(product))
	}
	return ProductPageResponse{Items: items, Total: total, Page: page, PageSize: pageSize, TotalPages: totalPages}
}
