// Package mymoduleb contains application services for module B.
package mymoduleb

import (
	"context"

	domain "github.com/your-org/ai-scaffolding-project/internal/domain/mymoduleB"
)

type FeatureReader interface {
	Get(context.Context, string) (domain.Feature, error)
}

type QueryFeatureService struct{ reader FeatureReader }

func (s QueryFeatureService) Execute(ctx context.Context, key string) (domain.Feature, error) {
	return s.reader.Get(ctx, key)
}
