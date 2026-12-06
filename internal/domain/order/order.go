// Package order contains the domain model and persistence port for orders.
package order

import (
	"context"
	"time"
)

type Status string

const StatusCreated Status = "created"

type Order struct {
	ID          string
	UserID      string
	ProductID   string
	Title       string
	ShopID      string
	TotalAmount int64
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// PageQuery describes a bounded, one-based page request.
type PageQuery struct {
	Page     int
	PageSize int
}

// Page is the domain result of an order list query.
type Page struct {
	Items []Order
	Total int64
}

// New applies the order creation invariant.
func New(id, userID, productID, title, shopID string, totalAmount int64) (Order, error) {
	if id == "" || userID == "" || productID == "" || title == "" || shopID == "" || totalAmount < 0 {
		return Order{}, ErrInvalidOrder
	}
	return Order{ID: id, UserID: userID, ProductID: productID, Title: title, ShopID: shopID, TotalAmount: totalAmount, Status: StatusCreated}, nil
}

// WithAttributes applies the supported order modification while preserving identity and status.
func (o Order) WithAttributes(userID, productID, title, shopID string, totalAmount int64) (Order, error) {
	if o.ID == "" || userID == "" || productID == "" || title == "" || shopID == "" || totalAmount < 0 {
		return Order{}, ErrInvalidOrder
	}
	o.UserID = userID
	o.ProductID = productID
	o.Title = title
	o.ShopID = shopID
	o.TotalAmount = totalAmount
	return o, nil
}

// Repository is the domain-owned persistence port.
type Repository interface {
	Save(context.Context, Order) error
	FindByID(context.Context, string) (Order, error)
	List(context.Context, PageQuery) (Page, error)
}
