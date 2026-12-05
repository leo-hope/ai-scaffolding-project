package mymodulea

import "errors"

var (
	ErrInvalidOrder  = errors.New("order id and user id are required")
	ErrOrderNotFound = errors.New("order not found")
)
