package facade

import (
	"reflect"

	"github.com/canonflow/backend-starter/pkg/response"
	"github.com/gofiber/fiber/v3"
)

type facadeResponse[T any] struct {
	Status int
	Data   T
	Meta   *response.Meta
	Errors []response.ErrorItem
}

func BuildResponse[T any]() *facadeResponse[T] {
	return &facadeResponse[T]{}
}

func (r *facadeResponse[T]) WithStatus(status int) *facadeResponse[T] {
	r.Status = status
	return r
}

func (r *facadeResponse[T]) WithData(data T) *facadeResponse[T] {
	r.Data = data
	return r
}

func (r *facadeResponse[T]) WithMeta(meta *response.Meta) *facadeResponse[T] {
	r.Meta = meta
	return r
}

func (r *facadeResponse[T]) WithError(code, message, field string) *facadeResponse[T] {
	r.Errors = append(r.Errors, response.ErrorItem{
		Code:    code,
		Message: message,
		Field:   field,
	})

	return r
}

func (r *facadeResponse[T]) WithErrors(errors []response.ErrorItem) *facadeResponse[T] {
	r.Errors = errors

	return r
}

func (r *facadeResponse[T]) JSON(c fiber.Ctx) error {
	// Default status
	if r.Status == 0 {
		if len(r.Errors) > 0 {
			r.Status = fiber.StatusBadRequest
		} else {
			r.Status = fiber.StatusOK
		}
	}

	// If there is an error, then send response error
	if len(r.Errors) > 0 {
		return c.Status(r.Status).
			JSON(
				response.APIResponse{
					Success: false,
					Data:    nil,
					Meta:    r.Meta,
					Errors:  r.Errors,
				},
			)
	}

	// If no data, then only send the status without body
	if reflect.ValueOf(&r.Data).Elem().IsZero() {
		return c.SendStatus(r.Status)
	}

	return c.Status(r.Status).
		JSON(response.Success(r.Data, r.Meta))
}
