package order

import "errors"

var (
	ErrInvalidOrder  = errors.New("order id, user id, and product id are required")
	ErrOrderNotFound = errors.New("order not found")
)
