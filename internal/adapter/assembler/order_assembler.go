// Package assembler converts domain models to transport models.
package assembler

import (
	"time"

	orderdomain "github.com/your-org/ai-scaffolding-project/internal/domain/order"
)

type OrderResponse struct {
	ID          string    `json:"id"`
	UserID      string    `json:"userId"`
	ProductID   string    `json:"productId"`
	Title       string    `json:"title"`
	ShopID      string    `json:"shopId"`
	TotalAmount int64     `json:"totalAmount"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type OrderPageResponse struct {
	Items      []OrderResponse `json:"items"`
	Total      int64           `json:"total"`
	Page       int             `json:"page"`
	PageSize   int             `json:"pageSize"`
	TotalPages int             `json:"totalPages"`
}

func ToOrderResponse(order orderdomain.Order) OrderResponse {
	return OrderResponse{ID: order.ID, UserID: order.UserID, ProductID: order.ProductID, Title: order.Title, ShopID: order.ShopID, TotalAmount: order.TotalAmount, Status: string(order.Status), CreatedAt: order.CreatedAt, UpdatedAt: order.UpdatedAt}
}

func ToOrderPageResponse(orders []orderdomain.Order, total int64, page, pageSize, totalPages int) OrderPageResponse {
	items := make([]OrderResponse, 0, len(orders))
	for _, order := range orders {
		items = append(items, ToOrderResponse(order))
	}
	return OrderPageResponse{Items: items, Total: total, Page: page, PageSize: pageSize, TotalPages: totalPages}
}
