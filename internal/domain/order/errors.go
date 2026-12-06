package order

import "errors"

var (
	ErrInvalidOrder  = errors.New("order id, user id, product id, title, shop id, and nonnegative total amount are required")
	ErrOrderNotFound = errors.New("order not found")
)
