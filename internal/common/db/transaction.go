// Package db contains database primitives shared by repositories.
package db

import "context"

type Transaction func(context.Context) error

type Transactor interface {
	WithinTransaction(context.Context, Transaction) error
}
