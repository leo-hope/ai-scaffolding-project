// Package pagination contains shared bounded-pagination policy for application services.
package pagination

import "errors"

const (
	DefaultPage     = 1
	DefaultPageSize = 10
	MaxPage         = 1000
	MaxPageSize     = 50
)

var (
	ErrPageOutOfRange     = errors.New("page must be between 1 and 1000")
	ErrPageSizeOutOfRange = errors.New("pageSize must be between 1 and 50")
)

func Validate(page, pageSize int) error {
	if page < 1 || page > MaxPage {
		return ErrPageOutOfRange
	}
	if pageSize < 1 || pageSize > MaxPageSize {
		return ErrPageSizeOutOfRange
	}
	return nil
}
