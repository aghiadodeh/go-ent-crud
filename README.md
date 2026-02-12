# GoLang Ent CRUD

Manage repetitive Fiber CRUDs Operations with a few lines of code using [ent](https://entgo.io) (Entity Framework for Go).

Inspired by [go-crud](https://github.com/aghiadodeh/go-crud) (GORM version), this package provides the same architecture and developer experience, adapted for ent's type-safe, code-generated approach.

## Install

```bash
go get github.com/aghiadodeh/go-ent-crud
```

---

## Features

- **Response Transformers** — Standardized API responses with `BaseResponse[T]`.
- **Localization** — Multi-language support via i18n middleware.
- **Base CRUD** — Create, Read, Update, and Delete with minimal boilerplate.
- **Pagination & Filtering** — Built-in pagination, sorting, and filtering support.
- **Type-Safe** — Leverages ent's generated code for compile-time safety.

---

## Initialize App with Fiber

```go
package main

import (
    "log"
    "myapp/core"
)

func main() {
    application, err := core.NewApp()
    if err != nil {
        log.Fatalf("Failed to initialize application: %v", err)
    }

    if err := application.Start(":8000"); err != nil {
        log.Fatalf("Application error: %v", err)
    }
}
```

```go
package core

import (
    "context"
    "log"

    "github.com/gofiber/fiber/v2"
    "myapp/ent"

    _ "github.com/lib/pq" // or your preferred driver
)

type App struct {
    fiber  *fiber.App
    Client *ent.Client
}

func NewApp() (*App, error) {
    // Initialize ent client
    client, err := ent.Open("postgres", "host=localhost port=5432 user=postgres dbname=mydb password=pass sslmode=disable")
    if err != nil {
        return nil, err
    }

    // Run auto migration
    if err := client.Schema.Create(context.Background()); err != nil {
        return nil, err
    }

    // Initialize Fiber App
    app := fiber.New(fiber.Config{
        AppName: "My API",
    })

    app.Get("/", func(c *fiber.Ctx) error {
        return c.JSON(fiber.Map{"status": "ok"})
    })

    return &App{
        fiber:  app,
        Client: client,
    }, nil
}

func (a *App) Start(address string) error {
    return a.fiber.Listen(address)
}
```

---

## BaseResponse

All API responses are wrapped in a standardized `BaseResponse`:

```go
type BaseResponse[T any] struct {
    Success    bool   `json:"success"`
    Data       T      `json:"data"`
    Message    string `json:"message"`
    StatusCode int    `json:"statusCode"`
}
```

---

## Middlewares

This package comes with three middlewares:

### 1. Error Handler

Transforms thrown errors into `BaseResponse`:

```go
import "github.com/aghiadodeh/go-ent-crud/middlewares"

app := fiber.New(fiber.Config{
    AppName:      "My API",
    ErrorHandler: middlewares.ExceptionHandler, // <-- add here
})
```

Now errors like:

```go
return fiber.NewError(404, "item_not_found")
```

Return:

```json
{
    "success": false,
    "data": null,
    "message": "item_not_found",
    "statusCode": 404
}
```

### 2. Localization

Multi-language support for API messages:

```go
import (
    "github.com/aghiadodeh/go-ent-crud/middlewares"
    "golang.org/x/text/language"
)

// Load translation files
i18nPath := []string{
    "locales/ar/i18n.ar.json",
    "locales/en/i18n.en.json",
}

if err := middlewares.InitLocalization(language.English, i18nPath); err != nil {
    log.Fatalf("Failed to initialize i18n: %v", err)
}
```

### 3. Response Transformer

Wraps all JSON responses in `BaseResponse`:

```go
app.Use(middlewares.ResponseTransformer)
```

A response like `{"status": "ok"}` becomes:

```json
{
    "success": true,
    "data": { "status": "ok" },
    "message": "Operation done successfully",
    "statusCode": 200
}
```

To skip transformation for a specific handler:

```go
func (c *MyController) ExportData(ctx *fiber.Ctx) error {
    ctx.Locals("skipResponseTransform", true)
    // ... return non-JSON response
}
```

---

## Manage CRUDs

### 1. Declare Ent Schema

Create your ent schema as usual:

```bash
go run -mod=mod entgo.io/ent/cmd/ent new Role
```

```go
// ent/schema/role.go
package schema

import (
    "time"

    "entgo.io/ent"
    "entgo.io/ent/schema/field"
)

type Role struct {
    ent.Schema
}

func (Role) Fields() []ent.Field {
    return []ent.Field{
        field.String("name_en").NotEmpty(),
        field.String("name_ar").NotEmpty(),
        field.Time("created_at").Default(time.Now),
        field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
    }
}
```

Then run code generation:

```bash
go generate ./ent
```

---

### 2. Declare DTOs

#### Create/Update DTOs

```go
package roles

type RoleCreateDto struct {
    NameEN string `json:"name_en" validate:"required"`
    NameAR string `json:"name_ar" validate:"required"`
}

type RoleUpdateDto struct {
    NameEN *string `json:"name_en,omitempty"`
    NameAR *string `json:"name_ar,omitempty"`
}
```

#### Filter DTO

```go
package roles

import "github.com/aghiadodeh/go-ent-crud/dto"

type RoleFilterDto struct {
    dto.BaseFilterDto

    NameEN *string `query:"name_en"`
    NameAR *string `query:"name_ar"`
}

func (f *RoleFilterDto) ToMap() (map[string]interface{}, error) {
    filters := f.BaseFilterDto.ToMapNoError()

    if f.NameEN != nil {
        filters["name_en"] = *f.NameEN
    }
    if f.NameAR != nil {
        filters["name_ar"] = *f.NameAR
    }

    return filters, nil
}
```

---

### 3. Declare Repository

Unlike the GORM version which provides a single generic `GormRepository`, the ent version uses **handler functions** to bridge ent's type-safe generated code with the generic CRUD interface.

**The key benefit of `EntConfig`**: you configure `SearchBuilder` and `FilterBuilders` once, and the repository **auto-generates** the `QueryBuilder` for you — no manual predicate wiring needed.

```go
package roles

import (
    "context"
    "fmt"
    "strconv"

    "myapp/ent"
    "myapp/ent/predicate"
    "myapp/ent/role"

    "github.com/aghiadodeh/go-ent-crud/configs"
    "github.com/aghiadodeh/go-ent-crud/dto"
    "github.com/aghiadodeh/go-ent-crud/repositories"
)

type RoleRepository interface {
    repositories.BaseRepository[ent.Role, configs.EntConfig]
}

func NewRoleRepository(client *ent.Client) RoleRepository {
    config := &configs.EntConfig{
        DefaultSort:  "created_at",
        DefaultOrder: configs.OrderDesc,

        // Search: auto-builds OR predicate across searchable fields
        SearchBuilder: func(search string) any {
            return role.Or(
                role.NameEnContainsFold(search),
                role.NameArContainsFold(search),
            )
        },

        // Filters: receives the typed FilterDto directly — no ToMap() needed
        FilterBuilder: func(filter dto.FilterDto) []any {
            f := filter.(*RoleFilterDto)
            var predicates []any
            if f.NameEN != nil {
                predicates = append(predicates, role.NameEnContainsFold(*f.NameEN))
            }
            if f.NameAR != nil {
                predicates = append(predicates, role.NameArContainsFold(*f.NameAR))
            }
            return predicates
        },
    }

    return repositories.NewEntRepository[ent.Role](config, repositories.EntRepositoryHandlers[ent.Role]{

        // Create a new role
        CreateFn: func(ctx context.Context, input any) (*ent.Role, error) {
            entity, ok := input.(ent.Role)
            if !ok {
                return nil, fmt.Errorf("invalid input type for create")
            }
            return client.Role.Create().
                SetNameEn(entity.NameEn).
                SetNameAr(entity.NameAr).
                Save(ctx)
        },

        // Find by primary key
        FindByIDFn: func(ctx context.Context, id any) (*ent.Role, error) {
            pk, err := toInt(id)
            if err != nil {
                return nil, err
            }
            return client.Role.Get(ctx, pk)
        },

        // Find all with sorting and pagination
        FindAllFn: func(ctx context.Context, filter dto.FilterDto, conditions any) ([]ent.Role, error) {
            query := client.Role.Query()
            // TypedPredicates converts []any from auto-built QueryBuilder to []predicate.Role
            predicates := repositories.TypedPredicates[predicate.Role](conditions)
            if len(predicates) > 0 {
                query = query.Where(predicates...)
            }
            query = applyRoleSorting(query, filter, config)

            results, err := query.All(ctx)
            if err != nil {
                return nil, err
            }
            return derefSlice(results), nil
        },

        // Find all with paging (returns entities + total count)
        FindAllWithPagingFn: func(ctx context.Context, filter dto.FilterDto, conditions any) ([]ent.Role, int64, error) {
            query := client.Role.Query()
            predicates := repositories.TypedPredicates[predicate.Role](conditions)
            if len(predicates) > 0 {
                query = query.Where(predicates...)
            }

            // Count total before pagination
            total, err := query.Clone().Count(ctx)
            if err != nil {
                return nil, 0, err
            }

            // Apply sorting and pagination
            query = applyRoleSorting(query, filter, config)
            query = query.Offset(repositories.GetOffset(filter)).Limit(repositories.GetLimit(filter))

            results, err := query.All(ctx)
            if err != nil {
                return nil, 0, err
            }
            return derefSlice(results), int64(total), nil
        },

        // Find one matching conditions
        FindOneFn: func(ctx context.Context, conditions any) (*ent.Role, error) {
            query := client.Role.Query()
            predicates := repositories.TypedPredicates[predicate.Role](conditions)
            if len(predicates) > 0 {
                query = query.Where(predicates...)
            }
            return query.First(ctx)
        },

        // Update by primary key
        UpdateByIDFn: func(ctx context.Context, id any, input any) (*ent.Role, error) {
            pk, err := toInt(id)
            if err != nil {
                return nil, err
            }
            entity, ok := input.(ent.Role)
            if !ok {
                return nil, fmt.Errorf("invalid input type for update")
            }
            builder := client.Role.UpdateOneID(pk)
            if entity.NameEn != "" {
                builder = builder.SetNameEn(entity.NameEn)
            }
            if entity.NameAr != "" {
                builder = builder.SetNameAr(entity.NameAr)
            }
            return builder.Save(ctx)
        },

        // Delete by primary key
        DeleteByIDFn: func(ctx context.Context, id any) error {
            pk, err := toInt(id)
            if err != nil {
                return err
            }
            return client.Role.DeleteOneID(pk).Exec(ctx)
        },

        // Count matching conditions
        CountFn: func(ctx context.Context, conditions any) (int64, error) {
            query := client.Role.Query()
            predicates := repositories.TypedPredicates[predicate.Role](conditions)
            if len(predicates) > 0 {
                query = query.Where(predicates...)
            }
            count, err := query.Count(ctx)
            return int64(count), err
        },

        // QueryBuilderFn is NOT needed here!
        // Predicates are auto-built from config.SearchBuilder and config.FilterBuilders.
    })
}

// Helper: apply sorting to a role query
func applyRoleSorting(query *ent.RoleQuery, filter dto.FilterDto, config *configs.EntConfig) *ent.RoleQuery {
    sortKey := repositories.GetSortKey(filter, config)
    if repositories.IsAscending(filter, config) {
        query = query.Order(ent.Asc(sortKey))
    } else {
        query = query.Order(ent.Desc(sortKey))
    }
    return query
}

// Helper: convert []*T to []T
func derefSlice[T any](items []*T) []T {
    result := make([]T, len(items))
    for i, item := range items {
        result[i] = *item
    }
    return result
}

// Helper: convert any to int
func toInt(id any) (int, error) {
    switch v := id.(type) {
    case int:
        return v, nil
    case int64:
        return int(v), nil
    case float64:
        return int(v), nil
    case string:
        return strconv.Atoi(v)
    default:
        return 0, fmt.Errorf("unsupported ID type: %T", id)
    }
}
```

> **No `QueryBuilderFn` needed** — `EntConfig.SearchBuilder` and `EntConfig.FilterBuilders` handle it automatically.
> If you need full custom control, you can still provide `QueryBuilderFn` and it will take priority over the config.

#### Repository Helpers

The package provides utility functions in `repositories`:

| Function | Description |
|---|---|
| `TypedPredicates[P](conditions)` | Converts `[]any` from auto-built QueryBuilder to typed `[]P` predicates |
| `GetSortKey(filter, config)` | Returns the sort key from filter or config default |
| `GetSortOrder(filter, config)` | Returns "asc" or "desc" from filter or config default |
| `GetOffset(filter)` | Calculates the query offset from page/per_page |
| `GetLimit(filter)` | Returns the per-page limit |
| `IsAscending(filter, config)` | Returns true if sort direction is ascending |
| `IsPaginationEnabled(filter)` | Returns true if pagination is enabled |

---

### 4. Declare Service

```go
package roles

import (
    "context"
    "myapp/ent"

    "github.com/aghiadodeh/go-ent-crud/configs"
    "github.com/aghiadodeh/go-ent-crud/services"
)

type RoleService interface {
    services.IBaseCrudService[ent.Role, configs.EntConfig]
    FindByName(ctx context.Context, name string) (*ent.Role, error)
}

type roleService struct {
    *services.EntCrudService[ent.Role]
}

func NewRoleService(repository RoleRepository) RoleService {
    return &roleService{
        EntCrudService: services.NewEntCrudService(repository),
    }
}

// Custom method
func (s *roleService) FindByName(ctx context.Context, name string) (*ent.Role, error) {
    return s.FindOne(ctx, []predicate.Role{
        role.NameEnContainsFold(name),
    }, nil)
}
```

---

### 5. Declare Controller

```go
package roles

import (
    "myapp/ent"

    "github.com/gofiber/fiber/v2"

    "github.com/aghiadodeh/go-ent-crud/controllers"
)

type RoleController struct {
    controllers.EntCrudController[ent.Role, RoleCreateDto, RoleUpdateDto, *RoleFilterDto]
    srv RoleService
}

func NewRoleController(service RoleService) *RoleController {
    baseController := controllers.NewEntBaseController[ent.Role, RoleCreateDto, RoleUpdateDto](
        service,
        func(ctx *fiber.Ctx) (*RoleFilterDto, error) {
            var filterDto RoleFilterDto
            if err := ctx.QueryParser(&filterDto); err != nil {
                return nil, fiber.NewError(fiber.StatusBadRequest, err.Error())
            }
            return &filterDto, nil
        },
    )
    controller := &RoleController{
        EntCrudController: *baseController,
        srv:               service,
    }
    controller.Mapper = controller // assign mapper
    return controller
}

// MapCreateDtoToEntity maps the create DTO to an ent entity
func (c *RoleController) MapCreateDtoToEntity(createDto RoleCreateDto) (ent.Role, error) {
    return ent.Role{
        NameEn: createDto.NameEN,
        NameAr: createDto.NameAR,
    }, nil
}

// MapUpdateDtoToEntity maps the update DTO to an ent entity
func (c *RoleController) MapUpdateDtoToEntity(updateDto RoleUpdateDto) (ent.Role, error) {
    role := ent.Role{}
    if updateDto.NameEN != nil {
        role.NameEn = *updateDto.NameEN
    }
    if updateDto.NameAR != nil {
        role.NameAr = *updateDto.NameAR
    }
    return role, nil
}
```

---

### 6. Register Routes

```go
// In your app setup
func RegisterRoutes(app *fiber.App, client *ent.Client) {
    // Initialize layers
    roleRepo := roles.NewRoleRepository(client)
    roleService := roles.NewRoleService(roleRepo)
    roleController := roles.NewRoleController(roleService)

    // Register routes
    roleGroup := app.Group("/roles")
    roleGroup.Post("/", roleController.Create)
    roleGroup.Get("/", roleController.FindAll)
    roleGroup.Get("/:id", roleController.FindOne)
    roleGroup.Put("/:id", roleController.Update)
    roleGroup.Delete("/:id", roleController.Delete)
}
```

---

### 7. Override Methods

You can override any controller method for custom logic:

```go
func (c *RoleController) FindAll(ctx *fiber.Ctx) error {
    filter, err := c.Filter(ctx)
    if err != nil {
        return fiber.NewError(fiber.StatusBadRequest, err.Error())
    }

    filterDto := filter.GetBase()
    conditions, err := c.Service.QueryBuilder(ctx.UserContext(), filter, nil)
    if err != nil {
        return fiber.NewError(fiber.StatusInternalServerError, err.Error())
    }

    // Inject custom predicates
    if predicates, ok := conditions.([]predicate.Role); ok {
        predicates = append(predicates, role.NameEnNEQ("system"))
        conditions = predicates
    }

    if filterDto.Pagination == nil || *filterDto.Pagination {
        response, err := c.Service.FindAllWithPaging(ctx.UserContext(), conditions, filter, nil)
        if err != nil {
            return err
        }
        return ctx.JSON(response)
    }

    items, err := c.Service.FindAll(ctx.UserContext(), conditions, filter, nil)
    if err != nil {
        return fiber.NewError(fiber.StatusInternalServerError, err.Error())
    }
    return ctx.JSON(items)
}
```

---

## API Summary

### Controller Methods

| Function | HTTP Method | Parsing Data From | Response |
|---|---|---|---|
| Create | POST | **Body** | T |
| Update | PUT | id from **Params**, updateDto from **Body** | T |
| FindAll | GET | **Query** | T[] / ListResponse[T] |
| FindOne | GET | id from **Params** | T |
| Delete | DELETE | id from **Params** | null |

### BaseFilterDto Query Parameters

| Parameter | Type | Description |
|---|---|---|
| `page` | int | Page number (default: 1) |
| `per_page` | int | Items per page (default: 10) |
| `pagination` | bool | Enable/disable pagination (default: true) |
| `search` | string | Search across searchable fields |
| `sort_key` | string | Field to sort by |
| `sort_dir` | string | Sort direction: ASC or DESC |

### EntConfig Options

| Field | Type | Description |
|---|---|---|
| `DefaultSort` | string | Default sort field (e.g., "created_at") |
| `DefaultOrder` | Order | Default sort direction (OrderAsc / OrderDesc) |
| `SearchBuilder` | `func(string) any` | Builds a search predicate (typically OR across fields) — auto-called by QueryBuilder |
| `FilterBuilder` | `func(FilterDto) []any` | Receives the typed FilterDto directly and returns filter predicates — auto-called by QueryBuilder |

### How EntConfig Auto-Builds Queries

Instead of writing a manual `QueryBuilderFn`, you configure `SearchBuilder` and `FilterBuilders` on `EntConfig`:

```go
config := &configs.EntConfig{
    DefaultSort:  "created_at",
    DefaultOrder: configs.OrderDesc,

    // Called when ?search=xxx is present
    SearchBuilder: func(search string) any {
        return role.Or(
            role.NameEnContainsFold(search),
            role.NameArContainsFold(search),
        )
    },

    // Receives the typed FilterDto directly — no ToMap() needed
    FilterBuilder: func(filter dto.FilterDto) []any {
        f := filter.(*RoleFilterDto)
        var predicates []any
        if f.NameEN != nil {
            predicates = append(predicates, role.NameEnContainsFold(*f.NameEN))
        }
        if f.NameAR != nil {
            predicates = append(predicates, role.NameArContainsFold(*f.NameAR))
        }
        return predicates
    },
}
```

The repository's `QueryBuilder` method automatically:
1. Checks `filter.Search` → calls `SearchBuilder` if non-empty
2. Calls `FilterBuilder` with the full typed FilterDto → gets filter predicates directly

No `ToMap()` conversion needed — you work with your typed FilterDto fields directly.

The result is a `[]any` of ent predicates, which you convert using `repositories.TypedPredicates[predicate.Role](conditions)` in your handler functions.

---

## Comparison with go-crud (GORM)

| Aspect | go-crud (GORM) | go-ent-crud (Ent) |
|---|---|---|
| ORM | GORM | ent (entgo.io) |
| Type Safety | Runtime (string-based queries) | Compile-time (generated code) |
| Schema Definition | Struct tags | Programmatic Go code |
| Repository | Single generic `GormRepository` | Handler-based `EntRepository` |
| Conditions | SQL strings (`"name = ?"`) | Typed predicates (`role.NameEQ()`) |
| Migrations | GORM AutoMigrate | ent auto-migration / Atlas |
| Middleware | Shared | Shared |
| Controller | Shared pattern | Shared pattern |

---

## License

MIT
