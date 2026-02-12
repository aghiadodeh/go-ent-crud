package services

import (
	"context"

	"github.com/aghiadodeh/go-ent-crud/dto"
	"github.com/aghiadodeh/go-ent-crud/models"
)

// IBaseCrudService defines the standard CRUD service operations.
// T is the entity type, C is the configuration type.
type IBaseCrudService[T any, C any] interface {
	// Create creates a new entity and returns it.
	Create(ctx context.Context, input any, config *C, args ...any) (*T, error)

	// Update updates an entity by its primary key and returns the updated entity.
	Update(ctx context.Context, id any, input any, config *C, args ...any) (*T, error)

	// FindAll returns all entities matching the given conditions and filter.
	FindAll(ctx context.Context, conditions any, filter dto.FilterDto, config *C, args ...any) ([]T, error)

	// FindAllWithPaging returns entities with pagination metadata.
	FindAllWithPaging(ctx context.Context, conditions any, filter dto.FilterDto, config *C, args ...any) (*models.ListResponse[T], error)

	// FindOne returns the first entity matching the given conditions.
	FindOne(ctx context.Context, conditions any, config *C, args ...any) (*T, error)

	// FindOneByPK returns an entity by its primary key.
	FindOneByPK(ctx context.Context, id any, config *C, args ...any) (*T, error)

	// Delete deletes entities matching the given conditions.
	Delete(ctx context.Context, conditions any, args ...any) error

	// DeleteOneByPK deletes a single entity by its primary key.
	DeleteOneByPK(ctx context.Context, id any, args ...any) error

	// Count returns the number of entities matching the given conditions.
	Count(ctx context.Context, conditions any, args ...any) (int64, error)

	// QueryBuilder builds query conditions from a filter DTO.
	QueryBuilder(ctx context.Context, filter dto.FilterDto, config *C, args ...any) (any, error)
}
