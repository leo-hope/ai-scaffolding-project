// Package helper contains small, dependency-free core helpers.
package helper

func Pointer[T any](value T) *T { return &value }
