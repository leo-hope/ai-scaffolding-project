// Package consumer contains message-consumer adapters.
package consumer

import "context"

type OrderCreatedHandler interface {
	Handle(context.Context, string) error
}

type OrderConsumer struct{ handler OrderCreatedHandler }

func (c OrderConsumer) Consume(ctx context.Context, orderID string) error {
	return c.handler.Handle(ctx, orderID)
}
