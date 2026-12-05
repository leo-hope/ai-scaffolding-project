// Package mymoduleB contains public plugin contracts for module B.
package mymoduleB

import "context"

// Handler is implemented by extensions handling module-B input.
type Handler interface {
	Handle(context.Context, Request) error
}

type Request struct{ ID string }
