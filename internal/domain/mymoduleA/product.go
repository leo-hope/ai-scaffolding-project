package mymodulea

import (
	"strings"
	"time"
)

type ProductStatus string

const (
	ProductStatusEnabled  ProductStatus = "enabled"
	ProductStatusDisabled ProductStatus = "disabled"
)

type Product struct {
	ID        string
	Name      string
	Price     int64
	Status    ProductStatus
	UpdatedAt time.Time
}

type ProductPage struct {
	Items []Product
	Total int64
}

func NewProduct(id, name string, price int64, status ProductStatus) (Product, error) {
	product := Product{ID: id, Name: strings.TrimSpace(name), Price: price, Status: status}
	if err := product.Validate(); err != nil {
		return Product{}, err
	}
	return product, nil
}

func (p Product) WithAttributes(name string, price int64, status ProductStatus) (Product, error) {
	p.Name = strings.TrimSpace(name)
	p.Price = price
	p.Status = status
	if err := p.Validate(); err != nil {
		return Product{}, err
	}
	return p, nil
}

func (p Product) Disable() Product {
	p.Status = ProductStatusDisabled
	return p
}

func (p Product) IsEnabled() bool { return p.Status == ProductStatusEnabled }

func (p Product) Validate() error {
	if p.ID == "" || p.Name == "" || p.Price < 0 {
		return ErrInvalidProduct
	}
	if p.Status != ProductStatusEnabled && p.Status != ProductStatusDisabled {
		return ErrInvalidProduct
	}
	return nil
}
