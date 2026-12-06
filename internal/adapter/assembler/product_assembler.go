package assembler

import (
	"time"

	productdomain "github.com/your-org/ai-scaffolding-project/internal/domain/product"
)

type ProductResponse struct {
	ID        string    `json:"id"`
	ShopID    string    `json:"shopId"`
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

func ToProductResponse(product productdomain.Product) ProductResponse {
	return ProductResponse{ID: product.ID, ShopID: product.ShopID, Name: product.Name, Price: product.Price, Status: string(product.Status), UpdatedAt: product.UpdatedAt}
}

func ToProductPageResponse(products []productdomain.Product, total int64, page, pageSize, totalPages int) ProductPageResponse {
	items := make([]ProductResponse, 0, len(products))
	for _, product := range products {
		items = append(items, ToProductResponse(product))
	}
	return ProductPageResponse{Items: items, Total: total, Page: page, PageSize: pageSize, TotalPages: totalPages}
}
