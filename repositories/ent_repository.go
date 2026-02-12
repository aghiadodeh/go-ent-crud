package repositories

import (
	"context"
	"fmt"

	"github.com/aghiadodeh/go-ent-crud/configs"
	"github.com/aghiadodeh/go-ent-crud/dto"
	"github.com/aghiadodeh/go-ent-crud/models"
)

// EntRepositoryHandlers contains the ent-specific handler functions for a given entity.
// Since ent generates typed code per entity, users must provide these handlers
// to bridge their ent client with the generic repository interface.
type EntRepositoryHandlers[T any] struct {
	// CreateFn creates a new entity from the given input.
	// The input is the value passed from the controller (typically a CreateDto mapped to entity).
	CreateFn func(ctx context.Context, input any) (*T, error)

	// BulkCreateFn creates multiple entities.
	BulkCreateFn func(ctx context.Context, inputs []any) ([]*T, error)

	// FindByIDFn finds a single entity by its primary key.
	FindByIDFn func(ctx context.Context, id any) (*T, error)

	// FindAllFn finds all entities matching the given conditions with sorting/pagination.
	// conditions is the value returned by QueryBuilder (typically ent predicates as []any).
	// filter contains the pagination and sorting parameters.
	FindAllFn func(ctx context.Context, filter dto.FilterDto, conditions any) ([]T, error)

	// FindAllWithPagingFn is like FindAllFn but also returns the total count.
	// Returns (entities, totalCount, error).
	FindAllWithPagingFn func(ctx context.Context, filter dto.FilterDto, conditions any) ([]T, int64, error)

	// FindOneFn finds the first entity matching the given conditions.
	FindOneFn func(ctx context.Context, conditions any) (*T, error)

	// UpdateByIDFn updates an entity by its primary key and returns the updated entity.
	UpdateByIDFn func(ctx context.Context, id any, input any) (*T, error)

	// DeleteByIDFn deletes an entity by its primary key.
	DeleteByIDFn func(ctx context.Context, id any) error

	// DeleteFn deletes entities matching the given conditions.
	DeleteFn func(ctx context.Context, conditions any) error

	// CountFn counts entities matching the given conditions.
	CountFn func(ctx context.Context, conditions any) (int64, error)

	// QueryBuilderFn builds query conditions (ent predicates) from a filter DTO.
	// This is OPTIONAL — if not provided, the repository auto-builds predicates
	// from EntConfig.FilterBuilders and EntConfig.SearchBuilder.
	//
	// Use this only when you need full custom control over predicate generation.
	QueryBuilderFn func(ctx context.Context, filter dto.FilterDto) (any, error)
}

// EntRepository implements BaseRepository[T, configs.EntConfig] using handler functions.
// It bridges ent's type-specific generated code with the generic CRUD interface.
type EntRepository[T any] struct {
	Config   *configs.EntConfig
	Handlers EntRepositoryHandlers[T]
}

// NewEntRepository creates a new EntRepository with the given config and handlers.
func NewEntRepository[T any](config *configs.EntConfig, handlers EntRepositoryHandlers[T]) *EntRepository[T] {
	return &EntRepository[T]{
		Config:   config,
		Handlers: handlers,
	}
}

// Create creates a new entity.
func (r *EntRepository[T]) Create(ctx context.Context, input any, args ...any) (*T, error) {
	if r.Handlers.CreateFn == nil {
		return nil, fmt.Errorf("CreateFn handler is not configured")
	}
	return r.Handlers.CreateFn(ctx, input)
}

// BulkCreate creates multiple entities.
func (r *EntRepository[T]) BulkCreate(ctx context.Context, inputs []any, args ...any) ([]*T, error) {
	if r.Handlers.BulkCreateFn == nil {
		return nil, fmt.Errorf("BulkCreateFn handler is not configured")
	}
	return r.Handlers.BulkCreateFn(ctx, inputs)
}

// UpdateByPK updates an entity by its primary key.
func (r *EntRepository[T]) UpdateByPK(ctx context.Context, id any, input any, args ...any) (*T, error) {
	if r.Handlers.UpdateByIDFn == nil {
		return nil, fmt.Errorf("UpdateByIDFn handler is not configured")
	}
	return r.Handlers.UpdateByIDFn(ctx, id, input)
}

// FindAll returns all entities matching the conditions.
func (r *EntRepository[T]) FindAll(ctx context.Context, conditions any, filter dto.FilterDto, config *configs.EntConfig, args ...any) ([]T, error) {
	if r.Handlers.FindAllFn == nil {
		return nil, fmt.Errorf("FindAllFn handler is not configured")
	}
	return r.Handlers.FindAllFn(ctx, filter, conditions)
}

// FindAllWithPaging returns entities with pagination.
func (r *EntRepository[T]) FindAllWithPaging(ctx context.Context, conditions any, filter dto.FilterDto, config *configs.EntConfig, args ...any) (*models.ListResponse[T], error) {
	if r.Handlers.FindAllWithPagingFn == nil {
		return nil, fmt.Errorf("FindAllWithPagingFn handler is not configured")
	}

	entities, total, err := r.Handlers.FindAllWithPagingFn(ctx, filter, conditions)
	if err != nil {
		return nil, err
	}

	return &models.ListResponse[T]{
		Total: total,
		Data:  entities,
	}, nil
}

// FindOne returns the first entity matching the conditions.
func (r *EntRepository[T]) FindOne(ctx context.Context, conditions any, config *configs.EntConfig, args ...any) (*T, error) {
	if r.Handlers.FindOneFn == nil {
		return nil, fmt.Errorf("FindOneFn handler is not configured")
	}
	return r.Handlers.FindOneFn(ctx, conditions)
}

// FindOneByPK returns an entity by its primary key.
func (r *EntRepository[T]) FindOneByPK(ctx context.Context, id any, config *configs.EntConfig, args ...any) (*T, error) {
	if r.Handlers.FindByIDFn == nil {
		return nil, fmt.Errorf("FindByIDFn handler is not configured")
	}
	return r.Handlers.FindByIDFn(ctx, id)
}

// Delete deletes entities matching the conditions.
func (r *EntRepository[T]) Delete(ctx context.Context, conditions any, args ...any) error {
	if r.Handlers.DeleteFn == nil {
		return fmt.Errorf("DeleteFn handler is not configured")
	}
	return r.Handlers.DeleteFn(ctx, conditions)
}

// DeleteOneByPK deletes a single entity by its primary key.
func (r *EntRepository[T]) DeleteOneByPK(ctx context.Context, id any, args ...any) error {
	if r.Handlers.DeleteByIDFn == nil {
		return fmt.Errorf("DeleteByIDFn handler is not configured")
	}
	return r.Handlers.DeleteByIDFn(ctx, id)
}

// Count returns the count of entities matching the conditions.
func (r *EntRepository[T]) Count(ctx context.Context, conditions any, args ...any) (int64, error) {
	if r.Handlers.CountFn == nil {
		return 0, fmt.Errorf("CountFn handler is not configured")
	}
	return r.Handlers.CountFn(ctx, conditions)
}

// QueryBuilder builds query conditions from a filter DTO.
//
// If a custom QueryBuilderFn handler is set, it takes priority.
// Otherwise, predicates are auto-built from EntConfig.SearchBuilder and
// EntConfig.FilterBuilders — meaning you often don't need to write this at all.
//
// The returned value is a []any slice of ent predicates that can be converted
// to typed predicates using the TypedPredicates helper.
func (r *EntRepository[T]) QueryBuilder(ctx context.Context, filter dto.FilterDto, config *configs.EntConfig, args ...any) (any, error) {
	// Custom handler takes priority
	if r.Handlers.QueryBuilderFn != nil {
		return r.Handlers.QueryBuilderFn(ctx, filter)
	}

	// Auto-build from config
	cfg := r.Config
	if config != nil {
		cfg = config
	}
	if cfg == nil {
		return nil, nil
	}

	var predicates []any
	base := filter.GetBase()

	// Auto-build search predicate
	if base.Search != nil && *base.Search != "" && cfg.SearchBuilder != nil {
		if p := cfg.SearchBuilder(*base.Search); p != nil {
			predicates = append(predicates, p)
		}
	}

	// Auto-build filter predicates directly from the typed FilterDto
	if cfg.FilterBuilder != nil {
		filterPredicates := cfg.FilterBuilder(filter)
		predicates = append(predicates, filterPredicates...)
	}

	return predicates, nil
}
