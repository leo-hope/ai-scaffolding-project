// Package rediscache contains cache repository implementations.
package rediscache

import (
	"context"
	"time"
)

type Client interface {
	Get(context.Context, string) (string, error)
	Set(context.Context, string, string, time.Duration) error
}

type Cache struct{ client Client }

func (c Cache) Put(ctx context.Context, key, value string, ttl time.Duration) error {
	return c.client.Set(ctx, key, value, ttl)
}
