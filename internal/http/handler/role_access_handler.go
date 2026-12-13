package handler

import (
	"fmt"

	"github.com/canonflow/backend-starter/internal/app/facade"
	"github.com/canonflow/backend-starter/internal/domain/access/dto"
	usecase "github.com/canonflow/backend-starter/internal/domain/access/usecase"
	"github.com/canonflow/backend-starter/internal/domain/user/model"
	"github.com/canonflow/backend-starter/pkg/response"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

const (
	LogPrefixListRole = "[RA-LR]"
	ErrCodeList       = "[RA-LR-001] " + "INTERNAL_SERVER_ERROR"
)

type RoleAccessHandler struct {
	RoleAccessUsecase usecase.IRoleAccessUsecase
}

func NewRoleAccessHandler(roleAccessHandler usecase.IRoleAccessUsecase) *RoleAccessHandler {
	return &RoleAccessHandler{
		RoleAccessUsecase: roleAccessHandler,
	}
}

func (h *RoleAccessHandler) ListOfRole(ctx fiber.Ctx) error {
	payload := new(dto.ListRoleRequest)

	if err := ctx.Bind().Query(payload); err != nil {
		facade.LogInfo(ctx.Context(), LogPrefixListRole+" Error parsing query", zap.String("error", err.Error()))
		return err
	}

	facade.LogInfo(ctx.Context(), LogPrefixListRole+" Payload",
		zap.Any("payload", payload),
		zap.String("request_uri", string(ctx.Request().URI().QueryString())),
	)
	roles, pagination, err := h.RoleAccessUsecase.ListRole(
		ctx.Context(),
		payload.Limit,
		payload.Page,
		payload.SearchColumn,
		payload.SearchValue,
		payload.SortBy,
		payload.Sort,
		true,
	)
	if err != nil {
		facade.LogInfo(ctx.Context(), fmt.Sprintf(LogPrefixListRole+" Error while getting role from usecase"),
			zap.String("error", err.Error()),
		)

		return facade.BuildResponse[any]().
			WithStatus(fiber.StatusInternalServerError).
			WithError(
				ErrCodeList,
				facade.Trans(ctx.Context(), "general.errors.500"),
				"-",
			).
			JSON(ctx)
	}

	return facade.BuildResponse[[]model.Role]().
		WithData(roles).
		WithMeta(&response.Meta{
			Pagination: pagination,
		}).
		WithStatus(fiber.StatusOK).
		JSON(ctx)
}
