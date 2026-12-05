// Package httpintegrator contains HTTP implementations of external gateways.
package httpintegrator

import (
	"context"
	"fmt"
	"net/http"

	"github.com/your-org/ai-scaffolding-project/internal/integration/baseintegrator"
	integrationiface "github.com/your-org/ai-scaffolding-project/internal/integration/interface"
)

type UserClient struct {
	BaseURL string
	Client  *http.Client
}

func (c UserClient) GetProfile(ctx context.Context, id string) (integrationiface.UserProfile, error) {
	endpoint, err := baseintegrator.Resolve(c.BaseURL, "/users/"+id)
	if err != nil {
		return integrationiface.UserProfile{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return integrationiface.UserProfile{}, err
	}
	client := c.Client
	if client == nil {
		client = http.DefaultClient
	}
	response, err := client.Do(request)
	if err != nil {
		return integrationiface.UserProfile{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return integrationiface.UserProfile{}, fmt.Errorf("user service returned %s", response.Status)
	}
	return integrationiface.UserProfile{ID: id}, nil
}
