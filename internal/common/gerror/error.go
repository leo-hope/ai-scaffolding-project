// Package gerror contains application error types.
package gerror

type Error struct {
	Code    string
	Message string
}

func (e Error) Error() string { return e.Code + ": " + e.Message }
