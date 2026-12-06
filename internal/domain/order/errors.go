package order

import "errors"

var (
	ErrInvalidOrder  = errors.New("order id, user id, and one or more valid order items are required")
	ErrOrderNotFound = errors.New("order not found")
)
