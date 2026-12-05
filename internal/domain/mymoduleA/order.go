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

// PageQuery describes a bounded, one-based page request.
type PageQuery struct {
	Page     int
	PageSize int
}

// OrderPage is the domain result of an order list query.
type OrderPage struct {
	Items []Order
	Total int64
}

// NewOrder applies the module's creation invariant.
func NewOrder(id, userID string) (Order, error) {
	if id == "" || userID == "" {
		return Order{}, ErrInvalidOrder
	}
	return Order{ID: id, UserID: userID, Status: StatusCreated}, nil
}

// WithUserID applies the supported order modification while preserving its identity and status.
func (o Order) WithUserID(userID string) (Order, error) {
	if o.ID == "" || userID == "" {
		return Order{}, ErrInvalidOrder
	}
	o.UserID = userID
	return o, nil
}

// Repository is the domain-owned persistence port.
type Repository interface {
	Save(context.Context, Order) error
	FindByID(context.Context, string) (Order, error)
	List(context.Context, PageQuery) (OrderPage, error)
}
