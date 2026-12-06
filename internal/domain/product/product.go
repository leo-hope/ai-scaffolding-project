// Package product contains the domain model and persistence port for products.
package product

import (
	"context"
	"strings"
	"time"
)

type Status string

const (
	StatusEnabled  Status = "enabled"
	StatusDisabled Status = "disabled"
)

type Product struct {
	ID        string
	ShopID    string
	Name      string
	Price     int64
	Status    Status
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Page struct {
	Items []Product
	Total int64
}

// PageQuery describes a bounded, one-based page request.
type PageQuery struct {
	Page     int
	PageSize int
}

func New(id, shopID, name string, price int64, status Status) (Product, error) {
	product := Product{ID: id, ShopID: strings.TrimSpace(shopID), Name: strings.TrimSpace(name), Price: price, Status: status}
	if err := product.Validate(); err != nil {
		return Product{}, err
	}
	return product, nil
}

func (p Product) WithAttributes(name string, price int64, status Status) (Product, error) {
	p.Name = strings.TrimSpace(name)
	p.Price = price
	p.Status = status
	if err := p.Validate(); err != nil {
		return Product{}, err
	}
	return p, nil
}

func (p Product) Disable() Product {
	p.Status = StatusDisabled
	return p
}

func (p Product) IsEnabled() bool { return p.Status == StatusEnabled }

func (p Product) Validate() error {
	if p.ID == "" || p.ShopID == "" || p.Name == "" || p.Price < 0 {
		return ErrInvalidProduct
	}
	if p.Status != StatusEnabled && p.Status != StatusDisabled {
		return ErrInvalidProduct
	}
	return nil
}

// Repository is the domain-owned persistence port.
type Repository interface {
	Save(context.Context, Product) error
	FindByID(context.Context, string) (Product, error)
	List(context.Context, PageQuery) (Page, error)
}
