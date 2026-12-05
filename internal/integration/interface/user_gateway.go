// Package integrationiface defines anti-corruption-layer contracts.
package integrationiface

import "context"

type UserProfile struct {
	ID   string
	Name string
}

type UserGateway interface {
	GetProfile(context.Context, string) (UserProfile, error)
}
