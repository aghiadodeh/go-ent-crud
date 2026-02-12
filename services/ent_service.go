package services

import (
	"context"

	"github.com/aghiadodeh/go-ent-crud/configs"
	"github.com/aghiadodeh/go-ent-crud/repositories"
)

// EntCrudService is the ent-specific service that wraps BaseCrudService
// with EntConfig as the configuration type.
type EntCrudService[T any] struct {
	BaseCrudService[T, configs.EntConfig, repositories.BaseRepository[T, configs.EntConfig]]
}

// NewEntCrudService creates a new EntCrudService with the given repository.
func NewEntCrudService[T any](repository repositories.BaseRepository[T, configs.EntConfig]) *EntCrudService[T] {
	return &EntCrudService[T]{
		BaseCrudService: *NewBaseCrudService(repository),
	}
}

// Update checks if the entity exists before updating.
func (s *EntCrudService[T]) Update(ctx context.Context, id any, input any, config *configs.EntConfig, args ...any) (*T, error) {
	// Verify entity exists
	existing, err := s.Repository.FindOneByPK(ctx, id, config, args...)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, nil
	}

	// Delegate to the repository's update
	return s.Repository.UpdateByPK(ctx, id, input, args...)
}
