// Package handler contains shared business handler contracts.
package handler

import "context"

type Handler[Request any, Response any] interface {
	Handle(context.Context, Request) (Response, error)
}
