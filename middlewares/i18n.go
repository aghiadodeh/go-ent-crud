package middlewares

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

type ctxKey string

// LangContextKey is the context key used to store the language.
const LangContextKey ctxKey = "lang"

const (
	// ContextLanguage is the Fiber locals key for the i18n localizer.
	ContextLanguage = "lang"
)

var (
	bundle *i18n.Bundle
)

// InitLocalization initializes the i18n bundle with the given default language and translation files.
func InitLocalization(defaultLanguage language.Tag, assets []string) error {
	// Initialize bundle
	bundle = i18n.NewBundle(defaultLanguage)
	bundle.RegisterUnmarshalFunc("json", json.Unmarshal)

	// Load translations
	for _, path := range assets {
		// Determine file type from extension
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".json" {
			continue // skip unsupported file types
		}

		// Load the message file
		if _, err := bundle.LoadMessageFile(path); err != nil {
			return err
		}
	}

	return nil
}

// I18nMiddleware sets up the i18n localizer for each request.
// It reads the language from the "Accept-Language" header, "lang" query param, or "lang" cookie.
func I18nMiddleware(defaultLanguage string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get language from header, query, cookie, or default
		lang := c.Get("Accept-Language", defaultLanguage)
		if l := c.Query("lang"); l != "" {
			lang = l
		}
		if l := c.Cookies("lang"); l != "" {
			lang = l
		}

		// Store language in context
		ctx := context.WithValue(c.UserContext(), LangContextKey, lang)
		c.SetUserContext(ctx)

		// Store localizer in Fiber locals
		localizer := i18n.NewLocalizer(bundle, lang)
		c.Locals(ContextLanguage, localizer)

		return c.Next()
	}
}

// GetLangFromContext extracts the language string from a context.
func GetLangFromContext(ctx context.Context) string {
	if l, ok := ctx.Value(LangContextKey).(string); ok {
		return l
	}
	return "en"
}

// GetLocalizer retrieves the i18n localizer from Fiber context.
func GetLocalizer(c *fiber.Ctx) *i18n.Localizer {
	if l, ok := c.Locals(ContextLanguage).(*i18n.Localizer); ok {
		return l
	}
	return i18n.NewLocalizer(bundle)
}

// Translate translates a message using the context's localizer.
func Translate(c *fiber.Ctx, messageID string, templateData map[string]interface{}) string {
	localizer := GetLocalizer(c)

	// Try to find message in i18n namespace first
	if translated, err := localizer.Localize(&i18n.LocalizeConfig{
		MessageID:    "i18n." + messageID,
		TemplateData: templateData,
	}); err == nil {
		return translated
	}

	// Fallback to regular message
	translated, err := localizer.Localize(&i18n.LocalizeConfig{
		MessageID:    messageID,
		TemplateData: templateData,
	})
	if err != nil {
		return messageID
	}
	return translated
}
