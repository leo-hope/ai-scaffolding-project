// Package util contains small generic utility functions.
package util

import "strings"

func IsBlank(value string) bool { return strings.TrimSpace(value) == "" }
