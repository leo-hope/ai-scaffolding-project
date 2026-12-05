// Package grpcintegrator contains gRPC implementations of external gateways.
package grpcintegrator

import (
	"context"

	integrationiface "github.com/your-org/ai-scaffolding-project/internal/integration/interface"
)

// UserRPC is implemented by generated gRPC clients behind this adapter.
type UserRPC interface {
	GetUser(context.Context, string) (string, error)
}

type UserClient struct{ RPC UserRPC }

func (c UserClient) GetProfile(ctx context.Context, id string) (integrationiface.UserProfile, error) {
	name, err := c.RPC.GetUser(ctx, id)
	return integrationiface.UserProfile{ID: id, Name: name}, err
}
