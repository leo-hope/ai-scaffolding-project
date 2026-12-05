// Package oss contains object-storage contracts.
package oss

import (
	"context"
	"io"
)

type Storage interface {
	Put(context.Context, string, io.Reader) error
	URL(context.Context, string) (string, error)
}
