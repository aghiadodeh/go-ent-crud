package controllers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aghiadodeh/go-ent-crud/configs"
	"github.com/aghiadodeh/go-ent-crud/dto"
	"github.com/aghiadodeh/go-ent-crud/services"
)

// EntCrudController is the ent-specific controller that wraps BaseCrudController
// with EntConfig as the configuration type.
//
// Type parameters:
//   - T: The ent entity type (e.g., ent.Role)
//   - CreateDto: The DTO for creating entities
//   - UpdateDto: The DTO for updating entities
//   - FilterDto: The DTO for filtering/querying entities
type EntCrudController[T any, CreateDto any, UpdateDto any, FilterDto dto.FilterDto] struct {
	BaseCrudController[T, configs.EntConfig, CreateDto, UpdateDto, FilterDto]
}

// NewEntBaseController creates a new EntCrudController.
func NewEntBaseController[T any, CreateDto any, UpdateDto any, FilterDto dto.FilterDto](
	service services.IBaseCrudService[T, configs.EntConfig],
	filter func(ctx *fiber.Ctx) (FilterDto, error),
) *EntCrudController[T, CreateDto, UpdateDto, FilterDto] {
	return &EntCrudController[T, CreateDto, UpdateDto, FilterDto]{
		BaseCrudController: *NewBaseCrudController[T, configs.EntConfig, CreateDto, UpdateDto](service, filter),
	}
}
