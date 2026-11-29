package middleware

import (
	"strings"

	appContext "github.com/canonflow/backend-starter/internal/app/context"
	"github.com/canonflow/backend-starter/internal/config"
	"github.com/canonflow/backend-starter/lang"
	"github.com/gofiber/fiber/v3"
)

func AppLocaleMiddleware(bundle *lang.Bundle) fiber.Handler {
	return func(c fiber.Ctx) error {
		locale := parseLocale(c.Get(fiber.HeaderAcceptLanguage), config.Get[string](config.AppFallbackLocale))

		ctx := appContext.WithLocale(c.Context(), bundle, locale)

		c.SetContext(ctx)
		return c.Next()
	}
}

// "id-ID,id;q=0.9,en;q=0.8" -> id
func parseLocale(header, fallback string) string {
	if header == "" {
		return fallback
	}

	first := strings.TrimSpace(strings.Split(header, ",")[0]) // "id-ID"
	first = strings.TrimSpace(strings.Split(first, ";")[0])
	first = strings.ToLower(strings.Split(first, "-")[0]) // "id"

	if first == "" {
		return fallback
	}

	return first
}
