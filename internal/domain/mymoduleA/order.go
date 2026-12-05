// Package mymodulea contains the business rules for module A orders.
package mymodulea

import "context"

type Status string

const StatusCreated Status = "created"

type Order struct {
	ID     string
	UserID string
	Status Status
}

// NewOrder applies the module's creation invariant.
func NewOrder(id, userID string) (Order, error) {
	if id == "" || userID == "" {
		return Order{}, ErrInvalidOrder
	}
	return Order{ID: id, UserID: userID, Status: StatusCreated}, nil
}

// Repository is the domain-owned persistence port.
type Repository interface {
	Save(context.Context, Order) error
	FindByID(context.Context, string) (Order, error)
}
