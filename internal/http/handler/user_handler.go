package handler

import (
	"errors"
	"fmt"
	"time"

	appContext "github.com/canonflow/backend-starter/internal/app/context"
	"github.com/canonflow/backend-starter/internal/app/facade"
	permissionRepository "github.com/canonflow/backend-starter/internal/app/permission/repository"
	"github.com/canonflow/backend-starter/internal/app/session"
	appVars "github.com/canonflow/backend-starter/internal/app/vars"
	"github.com/canonflow/backend-starter/internal/config"
	"github.com/canonflow/backend-starter/internal/domain/user/dto"
	"github.com/canonflow/backend-starter/internal/domain/user/model"
	usecase "github.com/canonflow/backend-starter/internal/domain/user/usecase"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const (
	LogPrefixSignUp    = "[USR-SU]"
	ErrCodeSignUpEmail = "[USR-SU-001]" + " BAD_REQUEST"

	LogPrefixSignIn             = "[USR-SI]"
	ErrCodeSignInInvalidPayload = "[USR-SI-001]" + " BAD_REQUEST"
	ErrCodeSignInEmail          = "[USR-SI-002]" + " NOT_FOUND"
	ErrCodeSignInPassword       = "[USR-SI-003]" + " NOT_FOUND"
	ErrCodeSignInAccessToken    = "[USR-SI-004]" + " INTERNAL_SERVER_ERROR"
	ErrCodeSignInSession        = "[USR-SI-005]" + " INTERNAL_SERVER_ERROR"

	ErrCodeSignOutSession = "[USE-SO-001]" + " INTERNAL_SERVER_ERROR"

	LogPrefixMe = "[USR-ME]"

	LogPrefixGetPermission = "[USR-GP]"
	ErrCodeGetPermission   = "[USR-GP-01]" + "INTERNAL_SERVER_ERROR"
)

type UserHandler struct {
	UserUsecase      usecase.IUserUsecase
	PermissionAccess permissionRepository.IPermissionAccess
	Session          *session.Session
}

func NewUserHandler(
	userUsecase usecase.IUserUsecase,
	permissionAccess permissionRepository.IPermissionAccess,
	session *session.Session,
) *UserHandler {
	return &UserHandler{
		UserUsecase:      userUsecase,
		PermissionAccess: permissionAccess,
		Session:          session,
	}
}

func (h *UserHandler) SignUp(ctx fiber.Ctx) error {
	var userDto dto.CreateUserRequest

	if err := ctx.Bind().Body(&userDto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	facade.LogInfo(ctx.Context(), LogPrefixSignUp+" Request payload parsed successfully",
		zap.String("email", userDto.Email),
	)

	// Check the email
	_, err := h.UserUsecase.FindBy(ctx.Context(), "email", userDto.Email, false)
	if err == nil {
		return facade.BuildResponse[any]().
			WithStatus(fiber.StatusBadGateway).
			WithError(
				ErrCodeSignUpEmail,
				facade.Trans(ctx.Context(), "auth.email_taken"),
				"email",
			).
			JSON(ctx)
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		facade.LogError(ctx.Context(), LogPrefixSignUp+" Failed to check existing email",
			zap.String("email", userDto.Email),
			zap.Error(err),
		)

		return facade.BuildResponse[any]().
			WithStatus(fiber.StatusInternalServerError).
			WithError(
				"INTERNAL_SERVER_ERROR",
				facade.Trans(ctx.Context(), "general.errors.general"),
				"-",
			).JSON(ctx)
	}

	facade.LogInfo(ctx.Context(), LogPrefixSignUp+" Creating user...",
		zap.String("email", userDto.Email),
	)

	// Create user
	user, err := h.UserUsecase.Create(ctx.Context(), userDto.Email, userDto.Password)
	if err != nil {
		return err
	}

	return facade.BuildResponse[model.User]().
		WithStatus(fiber.StatusCreated).
		WithData(user).
		JSON(ctx)
}

func (h *UserHandler) SignIn(ctx fiber.Ctx) error {
	var userDto dto.SignInRequest

	if err := ctx.Bind().Body(&userDto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, ErrCodeSignInInvalidPayload)
	}

	// Find by Email
	user, err := h.UserUsecase.FindBy(ctx.Context(), "email", userDto.Email, false)
	if err != nil {
		return facade.BuildResponse[any]().
			WithStatus(fiber.StatusNotFound).
			WithError(
				ErrCodeSignInPassword,
				facade.Trans(ctx.Context(), "general.errors.400"),
				"credentials",
			).
			JSON(ctx)
	}

	// Check Password
	if !h.UserUsecase.Authenticate(user, userDto.Password) {
		return facade.BuildResponse[any]().
			WithStatus(fiber.StatusNotFound).
			WithError(
				ErrCodeSignInPassword,
				facade.Trans(ctx.Context(), "general.errors.400"),
				"credentials",
			).
			JSON(ctx)
	}

	// Create Access Token
	tokenString, err := h.UserUsecase.CreateAccessToken(
		ctx.Context(),
		int(user.ID),
		user.Email,
		config.Get[string](config.AppKey),
		config.Get[uint](config.JWTDurationInMinute),
	)
	if err != nil {
		return facade.BuildResponse[any]().
			WithStatus(fiber.StatusInternalServerError).
			WithError(
				ErrCodeSignInAccessToken,
				facade.Trans(ctx.Context(), "general.errors.500"),
				"-",
			).
			JSON(ctx)
	}

	// Set Access Token to HTTP-Only Cookie
	facade.SetAuthToken(ctx, tokenString, config.Get[uint](config.JWTDurationInMinute))

	// Assign the access token
	user.AccessToken = tokenString

	if config.Get[bool](config.AuthSessionEnabled) {
		ttl := time.Minute * time.Duration(int(config.Get[uint](config.JWTDurationInMinute)))
		err := h.Session.Set(ctx.Context(), tokenString, string(user.ID), ttl)
		if err != nil {
			return facade.BuildResponse[any]().
				WithStatus(fiber.StatusInternalServerError).
				WithError(
					ErrCodeSignInSession,
					facade.Trans(ctx.Context(), "general.errors.500"),
					"-",
				).
				JSON(ctx)
		}
	}

	return facade.BuildResponse[*model.User]().
		WithStatus(fiber.StatusOK).
		WithData(user).
		JSON(ctx)
}

func (h *UserHandler) SignOut(ctx fiber.Ctx) error {
	token, err := facade.GetAuthToken(ctx)
	if err != nil {
		return err
	}
	facade.DeleteAuthToken(ctx)

	if config.Get[bool](config.AuthSessionEnabled) {
		err := h.Session.Logout(ctx.Context(), token)
		if err != nil {
			return facade.BuildResponse[any]().
				WithStatus(fiber.StatusInternalServerError).
				WithError(
					ErrCodeSignOutSession,
					facade.Trans(ctx.Context(), "general.errors.500"),
					"-",
				).
				JSON(ctx)
		}
	}

	return facade.BuildResponse[string]().
		WithStatus(fiber.StatusOK).
		WithData("success").
		JSON(ctx)
}

func (h *UserHandler) Me(ctx fiber.Ctx) error {
	userId, ok := facade.Get[int](ctx, appVars.JWTUserIDKey)

	if !ok {
		return facade.BuildResponse[any]().
			WithStatus(fiber.StatusUnauthorized).
			WithError(
				"UNAUTHORIZED_ACCESS",
				facade.Trans(ctx.Context(), "general.errors.401"),
				"-",
			).
			JSON(ctx)
	}

	user, err := h.UserUsecase.FindBy(ctx.Context(), "id", userId, false)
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

	facade.LogInfo(ctx.Context(), LogPrefixSignUp+" Parsing user information from token",
		zap.Int("id", userId),
	)

	return facade.BuildResponse[*model.User]().
		WithStatus(fiber.StatusOK).
		WithData(user).
		JSON(ctx)
}

func (h *UserHandler) GetPermission(ctx fiber.Ctx) error {
	ctxWrapper := appContext.NewFiberContextWrapper(ctx)

	userId, ok := appContext.GetLocal[int](ctxWrapper, appVars.JWTUserIDKey)

	if !ok {
		return facade.BuildResponse[any]().
			WithStatus(fiber.StatusUnauthorized).
			WithError(
				"UNAUTHORIZED_ACCESS",
				facade.Trans(ctx.Context(), "general.errors.401"),
				"-",
			).
			JSON(ctx)
	}

	permissions, err := h.PermissionAccess.GetUserPermissions(ctx.Context(), userId)
	if err != nil {
		facade.LogInfo(ctx.Context(), LogPrefixGetPermission+fmt.Sprintf(" Error while getting permissions: %v\n", err.Error()))

		return facade.BuildResponse[any]().
			WithStatus(fiber.StatusInternalServerError).
			WithError(
				ErrCodeGetPermission,
				facade.Trans(ctx.Context(), "general.errors.500"),
				"-",
			).
			JSON(ctx)
	}

	return facade.BuildResponse[[]string]().
		WithStatus(fiber.StatusOK).
		WithData(permissions).
		JSON(ctx)
}
