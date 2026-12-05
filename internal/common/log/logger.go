// Package applog contains the minimal logging interface used by application code.
package applog

import "context"

type Logger interface {
	Info(context.Context, string, ...any)
	Error(context.Context, string, ...any)
}
