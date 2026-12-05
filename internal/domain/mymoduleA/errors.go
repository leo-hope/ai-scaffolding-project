package mymodulea

import "errors"

var (
	ErrInvalidOrder    = errors.New("order id, user id, and product id are required")
	ErrOrderNotFound   = errors.New("order not found")
	ErrInvalidProduct  = errors.New("product id, name, nonnegative price, and valid status are required")
	ErrProductNotFound = errors.New("product not found")
	ErrProductDisabled = errors.New("product is disabled")
)
