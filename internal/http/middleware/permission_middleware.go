package middleware

import (
	"fmt"

	"github.com/canonflow/backend-starter/internal/app/facade"
	permissionRepository "github.com/canonflow/backend-starter/internal/app/permission/repository"
	appVars "github.com/canonflow/backend-starter/internal/app/vars"
	"github.com/canonflow/backend-starter/pkg/helpers"
	"github.com/gofiber/fiber/v3"
)

type on struct {
	Resource string
	Action   string
}

func (o *on) Get() string {
	return fmt.Sprintf("%s.%s", o.Resource, o.Action)
}

type PermissionConfig struct {
	PermissionAccess permissionRepository.IPermissionAccess
}

func OnResource(resource, action string) on {
	return on{
		Resource: resource,
		Action:   action,
	}
}

func Permission(cfg PermissionConfig, resource on, resources ...on) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		data := []string{resource.Get()}

		for _, r := range resources {
			data = append(data, r.Get())
		}

		data = helpers.RemoveDuplicates(data)

		userId, ok := facade.Get[int](ctx, appVars.JWTUserIDKey)

		if !ok {
			return facade.BuildResponse[any]().
				WithStatus(fiber.StatusForbidden).
				WithError(
					"FORBIDDEN",
					facade.Trans(ctx.Context(), "general.errors.403"),
					"-",
				).
				JSON(ctx)
		}

		pass, err := cfg.PermissionAccess.HasPermission(
			ctx.Context(),
			userId,
			data,
		)

		if !pass || err != nil {
			return facade.BuildResponse[any]().
				WithStatus(fiber.StatusForbidden).
				WithError(
					"FORBIDDEN",
					facade.Trans(ctx.Context(), "general.errors.403"),
					"-",
				).
				JSON(ctx)
		}

		return ctx.Next()
	}
}
