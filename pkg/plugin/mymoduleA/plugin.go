// Package repository contains public plugin contracts for module A.
package mymoduleA

import "context"

// Handler is implemented by extensions handling module-A input.
type Handler interface {
	Handle(context.Context, Request) error
}

type Request struct{ ID string }
