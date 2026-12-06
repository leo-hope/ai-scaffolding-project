package product

import "errors"

var (
	ErrInvalidProduct  = errors.New("product id, shop id, name, nonnegative price, and valid status are required")
	ErrProductNotFound = errors.New("product not found")
	ErrProductDisabled = errors.New("product is disabled")
)
