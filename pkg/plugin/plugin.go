// Package plugin defines stable extension contracts implemented outside this repository.
package plugin

import "context"

// Plugin is a named lifecycle extension.
type Plugin interface {
	Name() string
	Start(context.Context) error
}
