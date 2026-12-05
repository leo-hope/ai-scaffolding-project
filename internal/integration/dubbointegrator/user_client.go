// Package dubbointegrator contains Dubbo implementations of external gateways.
package dubbointegrator

import (
	"context"

	integrationiface "github.com/your-org/ai-scaffolding-project/internal/integration/interface"
)

type UserRPC interface {
	QueryUser(context.Context, string) (string, error)
}

type UserClient struct{ RPC UserRPC }

func (c UserClient) GetProfile(ctx context.Context, id string) (integrationiface.UserProfile, error) {
	name, err := c.RPC.QueryUser(ctx, id)
	return integrationiface.UserProfile{ID: id, Name: name}, err
}
