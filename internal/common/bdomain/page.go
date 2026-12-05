// Package bdomain holds transport-independent business data models.
package bdomain

type Page[T any] struct {
	Items []T
	Total int64
}
