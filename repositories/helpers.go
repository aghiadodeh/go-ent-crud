package repositories

import (
	"strings"

	"github.com/aghiadodeh/go-ent-crud/configs"
	"github.com/aghiadodeh/go-ent-crud/dto"
)

// TypedPredicates converts conditions (returned by QueryBuilder) into a typed predicate slice.
//
// QueryBuilder returns []any when auto-building from EntConfig. This helper converts
// that to the concrete predicate type your ent entity expects.
//
// Usage in your FindAllFn:
//
//	FindAllFn: func(ctx context.Context, filter dto.FilterDto, conditions any) ([]ent.Role, error) {
//	    query := client.Role.Query()
//	    predicates := repositories.TypedPredicates[predicate.Role](conditions)
//	    if len(predicates) > 0 {
//	        query = query.Where(predicates...)
//	    }
//	    // ... apply sorting, pagination, etc.
//	}
func TypedPredicates[P any](conditions any) []P {
	if conditions == nil {
		return nil
	}

	// Already the correct typed slice (e.g., from a custom QueryBuilderFn)
	if typed, ok := conditions.([]P); ok {
		return typed
	}

	// Auto-built []any slice from EntConfig builders
	if items, ok := conditions.([]any); ok {
		result := make([]P, 0, len(items))
		for _, item := range items {
			if typed, ok := item.(P); ok {
				result = append(result, typed)
			}
		}
		return result
	}

	// Single predicate (not in a slice)
	if typed, ok := conditions.(P); ok {
		return []P{typed}
	}

	return nil
}

// GetSortKey returns the sort key from the filter or the default from config.
func GetSortKey(filter dto.FilterDto, config *configs.EntConfig) string {
	base := filter.GetBase()
	if base.SortKey != nil && *base.SortKey != "" {
		return *base.SortKey
	}
	if config != nil && config.DefaultSort != "" {
		return config.DefaultSort
	}
	return "id"
}

// GetSortOrder returns the sort direction from the filter or the default from config.
// Returns "asc" or "desc".
func GetSortOrder(filter dto.FilterDto, config *configs.EntConfig) string {
	base := filter.GetBase()
	if base.SortDir != nil && *base.SortDir != "" {
		return strings.ToLower(*base.SortDir)
	}
	if config != nil && config.DefaultOrder != "" {
		return string(config.DefaultOrder)
	}
	return "desc"
}

// GetOffset calculates the query offset from filter pagination params.
func GetOffset(filter dto.FilterDto) int {
	base := filter.GetBase()
	page := base.Page
	if page <= 0 {
		page = 1
	}
	perPage := base.PerPage
	if perPage <= 0 {
		perPage = 10
	}
	return (page - 1) * perPage
}

// GetLimit returns the per-page limit from the filter.
func GetLimit(filter dto.FilterDto) int {
	base := filter.GetBase()
	if base.PerPage <= 0 {
		return 10
	}
	return base.PerPage
}

// IsPaginationEnabled returns true if pagination is enabled (default: true).
func IsPaginationEnabled(filter dto.FilterDto) bool {
	base := filter.GetBase()
	return base.Pagination == nil || *base.Pagination
}

// IsAscending returns true if the sort direction is ascending.
func IsAscending(filter dto.FilterDto, config *configs.EntConfig) bool {
	return GetSortOrder(filter, config) == "asc"
}
