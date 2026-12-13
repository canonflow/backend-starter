package facade

import (
	appContext "github.com/canonflow/backend-starter/internal/app/context"
	"github.com/gofiber/fiber/v3"
)

func SetAuthToken(
	c fiber.Ctx,
	value string,
	durationInMinutes uint,
) {
	wrapper := appContext.NewFiberContextWrapper(c)
	wrapper.SetToken(value, durationInMinutes)
}

func GetAuthToken(c fiber.Ctx) (string, error) {
	wrapper := appContext.NewFiberContextWrapper(c)
	return wrapper.GetToken()
}

func DeleteAuthToken(c fiber.Ctx) {
	wrapper := appContext.NewFiberContextWrapper(c)
	wrapper.DeleteToken()
}

func Set[T any](c fiber.Ctx, key string, value T) {
	wrapper := appContext.NewFiberContextWrapper(c)
	wrapper.SetLocal(key, value)
}

func Get[T any](c fiber.Ctx, key string) (T, bool) {
	var zero T
	wrapper := appContext.NewFiberContextWrapper(c)
	raw := wrapper.Local(key)
	if raw == nil {
		return zero, false
	}

	val, ok := raw.(T)
	if !ok {
		return zero, false
	}

	return val, true
}
