package middleware

import "errors"

var ErrRecoveredPanic = errors.New("request panicked")
