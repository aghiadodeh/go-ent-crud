package services

import (
	"context"

	"github.com/aghiadodeh/go-ent-crud/dto"
	"github.com/aghiadodeh/go-ent-crud/models"
	"github.com/aghiadodeh/go-ent-crud/repositories"
)

// BaseCrudService provides the default CRUD service implementation
// by delegating to the repository layer.
type BaseCrudService[T any, C any, R repositories.BaseRepository[T, C]] struct {
	Repository R
}

// NewBaseCrudService creates a new BaseCrudService with the given repository.
func NewBaseCrudService[T any, C any, R repositories.BaseRepository[T, C]](repository R) *BaseCrudService[T, C, R] {
	return &BaseCrudService[T, C, R]{Repository: repository}
}

// Create creates a new entity and returns it.
func (s *BaseCrudService[T, C, R]) Create(ctx context.Context, input any, config *C, args ...any) (*T, error) {
	return s.Repository.Create(ctx, input, args...)
}

// Update updates an entity by its primary key and returns the updated entity.
func (s *BaseCrudService[T, C, R]) Update(ctx context.Context, id any, input any, config *C, args ...any) (*T, error) {
	return s.Repository.UpdateByPK(ctx, id, input, args...)
}

// FindAll returns all entities matching the conditions.
func (s *BaseCrudService[T, C, R]) FindAll(ctx context.Context, conditions any, filter dto.FilterDto, config *C, args ...any) ([]T, error) {
	return s.Repository.FindAll(ctx, conditions, filter, config, args...)
}

// FindAllWithPaging returns entities with pagination metadata.
func (s *BaseCrudService[T, C, R]) FindAllWithPaging(ctx context.Context, conditions any, filter dto.FilterDto, config *C, args ...any) (*models.ListResponse[T], error) {
	return s.Repository.FindAllWithPaging(ctx, conditions, filter, config, args...)
}

// FindOne returns the first entity matching the conditions.
func (s *BaseCrudService[T, C, R]) FindOne(ctx context.Context, conditions any, config *C, args ...any) (*T, error) {
	return s.Repository.FindOne(ctx, conditions, config, args...)
}

// FindOneByPK returns an entity by its primary key.
func (s *BaseCrudService[T, C, R]) FindOneByPK(ctx context.Context, id any, config *C, args ...any) (*T, error) {
	return s.Repository.FindOneByPK(ctx, id, config, args...)
}

// Delete deletes entities matching the conditions.
func (s *BaseCrudService[T, C, R]) Delete(ctx context.Context, conditions any, args ...any) error {
	return s.Repository.Delete(ctx, conditions, args...)
}

// DeleteOneByPK deletes a single entity by its primary key.
func (s *BaseCrudService[T, C, R]) DeleteOneByPK(ctx context.Context, id any, args ...any) error {
	return s.Repository.DeleteOneByPK(ctx, id, args...)
}

// Count returns the number of entities matching the conditions.
func (s *BaseCrudService[T, C, R]) Count(ctx context.Context, conditions any, args ...any) (int64, error) {
	return s.Repository.Count(ctx, conditions, args...)
}

// QueryBuilder builds query conditions from a filter DTO.
func (s *BaseCrudService[T, C, R]) QueryBuilder(ctx context.Context, filter dto.FilterDto, config *C, args ...any) (any, error) {
	return s.Repository.QueryBuilder(ctx, filter, config, args...)
}
