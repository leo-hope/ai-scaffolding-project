// Package redisxtend contains Redis key helpers.
package redisxtend

import "strings"

func Key(parts ...string) string { return strings.Join(parts, ":") }
