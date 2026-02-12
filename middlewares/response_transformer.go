package middlewares

import (
	"encoding/json"

	"github.com/gofiber/fiber/v2"

	"github.com/aghiadodeh/go-ent-crud/models"
)

// ResponseTransformer wraps all successful JSON responses in a BaseResponse.
// Use it as a Fiber middleware: app.Use(middlewares.ResponseTransformer)
//
// To skip transformation for a specific handler, set:
//
//	ctx.Locals("skipResponseTransform", true)
func ResponseTransformer(ctx *fiber.Ctx) error {
	// Call next middleware/handler
	err := ctx.Next()
	if err != nil {
		return err
	}

	// Skip Transform
	if skip, ok := ctx.Locals("skipResponseTransform").(bool); ok && skip {
		return nil
	}

	// Get the status code
	statusCode := ctx.Response().StatusCode()
	success := statusCode >= 200 && statusCode <= 299

	// Default message
	message := "operation_done_successfully"
	if !success {
		return nil
	}

	// Translate the message
	message = Translate(ctx, message, nil)

	// Get the original response body
	originalBody := ctx.Response().Body()
	var data any
	if len(originalBody) > 0 {
		if err := json.Unmarshal(originalBody, &data); err != nil {
			// fallback: treat body as raw string if it's not valid JSON
			data = string(originalBody)
		}
	}

	// Check if response is already a BaseResponse
	var maybeMap map[string]interface{}
	if err := json.Unmarshal(originalBody, &maybeMap); err == nil {
		_, hasSuccess := maybeMap["success"]
		_, hasData := maybeMap["data"]
		_, hasMessage := maybeMap["message"]
		if hasSuccess && hasData && hasMessage {
			// Already in base response format
			return nil
		}
	}

	// Transform the response
	response := models.BaseResponse[any]{
		Success:    success,
		Data:       data,
		Message:    message,
		StatusCode: statusCode,
	}

	return ctx.JSON(response)
}
