// Package assembler converts domain models to transport models.
package assembler

import domain "github.com/your-org/ai-scaffolding-project/internal/domain/mymoduleA"

type OrderResponse struct {
	ID     string `json:"id"`
	UserID string `json:"userId"`
	Status string `json:"status"`
}

func ToOrderResponse(order domain.Order) OrderResponse {
	return OrderResponse{ID: order.ID, UserID: order.UserID, Status: string(order.Status)}
}
