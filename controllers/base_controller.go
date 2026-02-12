package controllers

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"

	"github.com/aghiadodeh/go-ent-crud/dto"
	"github.com/aghiadodeh/go-ent-crud/services"
)

// CreateDtoMapper maps create/update DTOs to the entity type.
// The controller uses this to convert parsed request bodies into entities
// before passing them to the service layer.
type CreateDtoMapper[CreateDto any, UpdateDto any, T any] interface {
	MapCreateDtoToEntity(createDto CreateDto) (T, error)
	MapUpdateDtoToEntity(updateDto UpdateDto) (T, error)
}

// BaseCrudController provides standard CRUD HTTP handlers for a Fiber app.
// It parses request data and delegates to the service layer.
//
// Type parameters:
//   - T: The entity type
//   - C: The repository configuration type
//   - CreateDto: The DTO type for creating entities
//   - UpdateDto: The DTO type for updating entities
//   - FilterDto: The DTO type for filtering/querying entities
type BaseCrudController[T any, C any, CreateDto any, UpdateDto any, FilterDto dto.FilterDto] struct {
	Service services.IBaseCrudService[T, C]
	Filter  func(ctx *fiber.Ctx) (FilterDto, error)
	Mapper  CreateDtoMapper[CreateDto, UpdateDto, T]
}

// NewBaseCrudController creates a new BaseCrudController.
func NewBaseCrudController[T any, C any, CreateDto any, UpdateDto any, FilterDto dto.FilterDto](
	service services.IBaseCrudService[T, C],
	filter func(ctx *fiber.Ctx) (FilterDto, error),
) *BaseCrudController[T, C, CreateDto, UpdateDto, FilterDto] {
	return &BaseCrudController[T, C, CreateDto, UpdateDto, FilterDto]{
		Service: service,
		Filter:  filter,
	}
}

// Create handles POST requests to create a new entity.
// It parses the request body into CreateDto, validates it,
// maps it to the entity type, and creates it via the service.
func (c *BaseCrudController[T, C, CreateDto, UpdateDto, FilterDto]) Create(ctx *fiber.Ctx) error {
	var createDto CreateDto

	// 1. Parse request body
	if err := ctx.BodyParser(&createDto); err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	}

	// 2. Validate parsed data
	validate := validator.New()
	if err := validate.Struct(createDto); err != nil {
		var messages []string
		for _, err := range err.(validator.ValidationErrors) {
			messages = append(messages, fmt.Sprintf("%s is %s", err.Field(), err.Tag()))
		}
		return fiber.NewError(fiber.StatusBadRequest, strings.Join(messages, ", "))
	}

	// 3. Map DTO to entity
	if c.Mapper == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "No Mapper")
	}
	entity, err := c.Mapper.MapCreateDtoToEntity(createDto)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	// 4. Create via service
	item, err := c.Service.Create(ctx.UserContext(), entity, nil)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return ctx.JSON(item)
}

// Update handles PUT/PATCH requests to update an entity by ID.
// It parses the request body into UpdateDto, validates it,
// maps it to the entity type, and updates it via the service.
func (c *BaseCrudController[T, C, CreateDto, UpdateDto, FilterDto]) Update(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	var updateDto UpdateDto

	// 1. Parse request body
	if err := ctx.BodyParser(&updateDto); err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	}

	// 2. Validate parsed data
	validate := validator.New()
	if err := validate.Struct(updateDto); err != nil {
		var messages []string
		for _, err := range err.(validator.ValidationErrors) {
			messages = append(messages, fmt.Sprintf("%s is %s", err.Field(), err.Tag()))
		}
		return fiber.NewError(fiber.StatusBadRequest, strings.Join(messages, ", "))
	}

	// 3. Map DTO to entity
	if c.Mapper == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "No Mapper")
	}
	entity, err := c.Mapper.MapUpdateDtoToEntity(updateDto)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	// 4. Update via service
	item, err := c.Service.Update(ctx.UserContext(), id, entity, nil)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	if item == nil {
		return fiber.NewError(fiber.StatusNotFound, "item_not_found")
	}

	return ctx.JSON(item)
}

// FindAll handles GET requests to list entities with optional pagination and filtering.
func (c *BaseCrudController[T, C, CreateDto, UpdateDto, FilterDto]) FindAll(ctx *fiber.Ctx) error {
	filter, err := c.Filter(ctx)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if c.Service == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "BaseService is null, check controller injection")
	}

	filterDto := filter.GetBase()
	conditions, err := c.Service.QueryBuilder(ctx.UserContext(), filter, nil)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	if filterDto.Pagination == nil || *filterDto.Pagination {
		response, err := c.Service.FindAllWithPaging(ctx.UserContext(), conditions, filter, nil)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		return ctx.JSON(response)
	}

	items, err := c.Service.FindAll(ctx.UserContext(), conditions, filter, nil)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return ctx.JSON(items)
}

// FindOne handles GET requests to retrieve a single entity by ID.
func (c *BaseCrudController[T, C, CreateDto, UpdateDto, FilterDto]) FindOne(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	item, err := c.Service.FindOneByPK(ctx.UserContext(), id, nil)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if item == nil {
		return fiber.NewError(fiber.StatusNotFound, "item_not_found")
	}
	return ctx.JSON(item)
}

// Delete handles DELETE requests to remove an entity by ID.
func (c *BaseCrudController[T, C, CreateDto, UpdateDto, FilterDto]) Delete(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	if err := c.Service.DeleteOneByPK(ctx.UserContext(), id); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return ctx.JSON(nil)
}
