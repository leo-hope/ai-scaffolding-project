// Package mymodulea contains the business rules for module A orders.
package mymodulea

import (
	"context"
	"time"
)

type Status string

const StatusCreated Status = "created"

type Order struct {
	ID        string
	UserID    string
	ProductID string
	Status    Status
	UpdatedAt time.Time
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
func NewOrder(id, userID, productID string) (Order, error) {
	if id == "" || userID == "" || productID == "" {
		return Order{}, ErrInvalidOrder
	}
	return Order{ID: id, UserID: userID, ProductID: productID, Status: StatusCreated}, nil
}

// WithAttributes applies the supported order modification while preserving identity and status.
func (o Order) WithAttributes(userID, productID string) (Order, error) {
	if o.ID == "" || userID == "" || productID == "" {
		return Order{}, ErrInvalidOrder
	}
	o.UserID = userID
	o.ProductID = productID
	return o, nil
}

// Repository is the domain-owned persistence port.
type Repository interface {
	Save(context.Context, Order) error
	FindByID(context.Context, string) (Order, error)
	List(context.Context, PageQuery) (OrderPage, error)
}

// ProductRepository is the domain-owned port for products required by orders.
type ProductRepository interface {
	Save(context.Context, Product) error
	FindByID(context.Context, string) (Product, error)
	List(context.Context, PageQuery) (ProductPage, error)
}
