// Package commoninit coordinates common infrastructure initialization.
package commoninit

import "context"

// Initializer represents one startup component.
type Initializer interface {
	Init(context.Context) error
}

var initializers []Initializer

// Register adds an initializer. Register components during program setup.
func Register(initializer Initializer) { initializers = append(initializers, initializer) }

// Run initializes registered components in registration order.
func Run(ctx context.Context) error {
	for _, initializer := range initializers {
		if err := initializer.Init(ctx); err != nil {
			return err
		}
	}
	return nil
}
