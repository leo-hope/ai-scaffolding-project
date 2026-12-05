// Package mymoduleb contains infrastructure implementations for module B.
package mymoduleb

import (
	"context"

	domain "github.com/your-org/ai-scaffolding-project/internal/domain/mymoduleB"
)

type FeatureStore struct{ values map[string]domain.Feature }

func NewFeatureStore(values map[string]domain.Feature) FeatureStore {
	return FeatureStore{values: values}
}

func (s FeatureStore) Get(_ context.Context, key string) (domain.Feature, error) {
	return s.values[key], nil
}
