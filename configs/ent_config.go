package configs

import "github.com/aghiadodeh/go-ent-crud/dto"

// Order represents the sort direction for queries.
type Order string

const (
	OrderAsc  Order = "asc"
	OrderDesc Order = "desc"
)

// EntConfig holds configuration for an ent entity's CRUD behavior.
//
// The key fields are FilterBuilder and SearchBuilder — these allow the
// repository to auto-generate query predicates from filter DTOs,
// eliminating the need for a manual QueryBuilderFn.
type EntConfig struct {
	// DefaultSort is the default field to sort by (e.g., "created_at").
	DefaultSort string

	// DefaultOrder is the default sort direction (asc or desc).
	DefaultOrder Order

	// SearchBuilder creates a search predicate from the "search" query parameter.
	// Called automatically by QueryBuilder when the filter has a non-empty Search value.
	//
	// Typically returns an OR predicate across multiple searchable fields.
	//
	// Example:
	//   SearchBuilder: func(search string) any {
	//       return role.Or(
	//           role.NameEnContainsFold(search),
	//           role.NameArContainsFold(search),
	//       )
	//   }
	SearchBuilder func(search string) any

	// FilterBuilder receives the full FilterDto and returns ent predicates directly.
	// Called automatically by QueryBuilder to convert filter parameters to predicates.
	//
	// This works with the typed FilterDto directly — no ToMap() conversion needed.
	//
	// Example:
	//   FilterBuilder: func(filter dto.FilterDto) []any {
	//       f := filter.(*RoleFilterDto)
	//       var predicates []any
	//       if f.NameEN != nil {
	//           predicates = append(predicates, role.NameEnContainsFold(*f.NameEN))
	//       }
	//       if f.NameAR != nil {
	//           predicates = append(predicates, role.NameArContainsFold(*f.NameAR))
	//       }
	//       return predicates
	//   }
	FilterBuilder func(filter dto.FilterDto) []any
}

// Implement RepositoryConfig interface.
func (c *EntConfig) IsRepositoryConfig() {}
