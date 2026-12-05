// Package repo contains database repository implementations.
package repo

import "context"

// Executor is the narrow database interface required by repository methods.
type Executor interface {
	ExecContext(context.Context, string, ...any) error
}

type OrderRepository struct{ db Executor }

func (r OrderRepository) MarkProcessed(ctx context.Context, id string) error {
	return r.db.ExecContext(ctx, "UPDATE orders SET processed = 1 WHERE id = ?", id)
}
