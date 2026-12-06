// Package order contains the domain model and persistence port for orders.
package order

import (
	"context"
	"math"
	"strings"
	"time"
)

type Status string

const StatusCreated Status = "created"

type Order struct {
	ID          string
	UserID      string
	Title       string
	ShopID      string
	TotalAmount int64
	Status      Status
	Items       []OrderItem
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// OrderItem is an immutable product snapshot captured when an order is saved.
type OrderItem struct {
	ID          int64
	ProductID   string
	Title       string
	ShopID      string
	UnitPrice   int64
	Quantity    int64
	TotalAmount int64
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
func New(id, userID string, items []OrderItem) (Order, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(userID) == "" {
		return Order{}, ErrInvalidOrder
	}
	title, shopID, totalAmount, err := attributesFromItems(items)
	if err != nil {
		return Order{}, err
	}
	return Order{ID: id, UserID: userID, Title: title, ShopID: shopID, TotalAmount: totalAmount, Status: StatusCreated, Items: cloneItems(items)}, nil
}

// WithAttributes applies the supported order modification while preserving identity and status.
func (o Order) WithAttributes(userID string, items []OrderItem) (Order, error) {
	if strings.TrimSpace(o.ID) == "" || strings.TrimSpace(userID) == "" {
		return Order{}, ErrInvalidOrder
	}
	title, shopID, totalAmount, err := attributesFromItems(items)
	if err != nil {
		return Order{}, err
	}
	o.UserID = userID
	o.Title = title
	o.ShopID = shopID
	o.TotalAmount = totalAmount
	o.Items = cloneItems(items)
	return o, nil
}

func attributesFromItems(items []OrderItem) (string, string, int64, error) {
	if len(items) == 0 {
		return "", "", 0, ErrInvalidOrder
	}

	var total int64
	for index, item := range items {
		if strings.TrimSpace(item.ProductID) == "" || strings.TrimSpace(item.Title) == "" || strings.TrimSpace(item.ShopID) == "" || item.UnitPrice < 0 || item.Quantity <= 0 {
			return "", "", 0, ErrInvalidOrder
		}
		if item.UnitPrice > math.MaxInt64/item.Quantity {
			return "", "", 0, ErrInvalidOrder
		}
		lineTotal := item.UnitPrice * item.Quantity
		if total > math.MaxInt64-lineTotal {
			return "", "", 0, ErrInvalidOrder
		}
		if item.TotalAmount != 0 && item.TotalAmount != lineTotal {
			return "", "", 0, ErrInvalidOrder
		}
		items[index].TotalAmount = lineTotal
		total += lineTotal
	}
	return items[0].Title, items[0].ShopID, total, nil
}

func cloneItems(items []OrderItem) []OrderItem {
	cloned := make([]OrderItem, len(items))
	copy(cloned, items)
	for index := range cloned {
		cloned[index].TotalAmount = cloned[index].UnitPrice * cloned[index].Quantity
	}
	return cloned
}

// Repository is the domain-owned persistence port.
type Repository interface {
	Save(context.Context, Order) error
	FindByID(context.Context, string) (Order, error)
	List(context.Context, PageQuery) (Page, error)
}
