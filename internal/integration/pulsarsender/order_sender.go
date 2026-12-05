// Package pulsarsender contains outbound Pulsar message adapters.
package pulsarsender

import "context"

type Producer interface {
	Send(context.Context, []byte) error
}

type OrderSender struct{ producer Producer }

func (s OrderSender) SendCreated(ctx context.Context, orderID string) error {
	return s.producer.Send(ctx, []byte(orderID))
}
