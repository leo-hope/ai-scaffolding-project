// Package middleware contains reusable transport middleware helpers.
package middleware

import "context"

type Next func(context.Context) error

func Recover(ctx context.Context, next Next) (err error) {
	defer func() {
		if recover() != nil {
			err = ErrRecoveredPanic
		}
	}()
	return next(ctx)
}
