package repositories

import (
	"context"

	"github.com/aghiadodeh/go-ent-crud/dto"
	"github.com/aghiadodeh/go-ent-crud/models"
)

// RepositoryConfig is a marker interface for repository configurations.
type RepositoryConfig interface {
	IsRepositoryConfig()
}

// BaseRepository defines the standard CRUD operations for any entity.
// T is the entity type, C is the configuration type.
type BaseRepository[T any, C any] interface {
	// Create creates a new entity from the given input and returns it.
	Create(ctx context.Context, input any, args ...any) (*T, error)

	// BulkCreate creates multiple entities from the given inputs.
	BulkCreate(ctx context.Context, inputs []any, args ...any) ([]*T, error)

	// UpdateByPK updates an entity by its primary key and returns the updated entity.
	UpdateByPK(ctx context.Context, id any, input any, args ...any) (*T, error)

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
	// For ent, this typically returns ent predicates (e.g., []predicate.Role).
	QueryBuilder(ctx context.Context, filter dto.FilterDto, config *C, args ...any) (any, error)
}
