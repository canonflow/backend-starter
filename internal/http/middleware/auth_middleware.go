package middleware

import (
	"errors"

	"github.com/canonflow/backend-starter/internal/app/facade"
	"github.com/canonflow/backend-starter/internal/app/session"
	appVars "github.com/canonflow/backend-starter/internal/app/vars"
	"github.com/canonflow/backend-starter/internal/config"
	"github.com/canonflow/backend-starter/pkg"
	"github.com/gofiber/fiber/v3"
)

func AuthMiddleware(jwtSecret string, session *session.Session) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		token, err := facade.GetAuthToken(ctx)

		if err != nil || token == "" {
			return facade.BuildResponse[any]().
				WithStatus(fiber.StatusUnauthorized).
				WithError(
					"UNAUTHORIZED_ACCESS",
					facade.Trans(ctx.Context(), "general.errors.401"),
					"-",
				).
				JSON(ctx)
		}

		if config.Get[bool](config.AuthSessionEnabled) {
			_, err := session.Validate(ctx.Context(), token)
			if err != nil {
				return facade.BuildResponse[any]().
					WithStatus(fiber.StatusUnauthorized).
					WithError(
						"UNAUTHORIZED_ACCESS",
						facade.Trans(ctx.Context(), "general.errors.401"),
						"-",
					).
					JSON(ctx)
			}
		}

		claims, err := pkg.ParseToken(token, jwtSecret)
		if err != nil {
			if errors.Is(err, pkg.ErrTokenExpired) {
				return facade.BuildResponse[any]().
					WithStatus(fiber.StatusUnauthorized).
					WithError(
						"TOKEN_EXPIRED",
						facade.Trans(ctx.Context(), "auth.token_expired"),
						"-",
					).
					JSON(ctx)
			}
			return facade.BuildResponse[any]().
				WithStatus(fiber.StatusUnauthorized).
				WithError(
					"UNAUTHORIZED_ACCESS",
					facade.Trans(ctx.Context(), "general.errors.401"),
					"-",
				).
				JSON(ctx)
		}

		userID, err := pkg.GetUserIDFromClaims(claims)
		if err != nil {
			return facade.BuildResponse[any]().
				WithStatus(fiber.StatusUnauthorized).
				WithError(
					"UNAUTHORIZED_ACCESS",
					facade.Trans(ctx.Context(), "general.errors.401"),
					"-",
				).
				JSON(ctx)
		}

		email, err := pkg.GetEmailFromClaims(claims)
		if err != nil {
			return facade.BuildResponse[any]().
				WithStatus(fiber.StatusUnauthorized).
				WithError(
					"UNAUTHORIZED_ACCESS",
					facade.Trans(ctx.Context(), "general.errors.401"),
					"-",
				).
				JSON(ctx)
		}

		// Make user info available to downstream handlers
		facade.Set(ctx, appVars.JWTUserIDKey, userID)
		facade.Set(ctx, appVars.JWTEmailKey, email)

		return ctx.Next()
	}
}
