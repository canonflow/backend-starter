package app

import (
	"github.com/canonflow/backend-starter/internal/app/cache"
	"github.com/canonflow/backend-starter/internal/app/permission"
	"github.com/canonflow/backend-starter/internal/app/session"
	"github.com/canonflow/backend-starter/internal/config"
	accessFactory "github.com/canonflow/backend-starter/internal/domain/access/factory"
	userFactory "github.com/canonflow/backend-starter/internal/domain/user/factory"
	"github.com/canonflow/backend-starter/internal/http/delivery"
	"github.com/canonflow/backend-starter/internal/http/handler"
	"github.com/canonflow/backend-starter/internal/http/middleware"
	"github.com/canonflow/backend-starter/lang"

	"github.com/gofiber/fiber/v3"
	fiberredis "github.com/gofiber/storage/redis/v3"
	redigo "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB     *gorm.DB
	App    *fiber.App
	Redis  *redigo.Client
	Bundle *lang.Bundle
}

func Bootstrap(cfg *BootstrapConfig) {
	cacheRepo := cache.ResolveCacheRepositoryRedis()
	permissionAccessStorage := permission.ResolvePermissionRepository(cfg.DB, cfg.Redis)
	session := session.NewSession(cfg.Redis, config.Get[string](config.AppKey))

	// Setup Repo
	userRepository := userFactory.ResolveUserRepository(cfg.DB)
	accessRepo := accessFactory.ResolveAccessRepository(cfg.DB)

	// Setup Usecase
	userUsecase := userFactory.ResolveUserUseCaseV1(cfg.DB, userRepository)
	accessUsecase := accessFactory.ResolveAccessUseCaseV1(cfg.DB, cacheRepo, accessRepo)

	// Setup Handler
	userHandler := handler.NewUserHandler(userUsecase, permissionAccessStorage, session)
	accessHandler := handler.NewRoleAccessHandler(accessUsecase)

	// Setup Default Middlewares
	requestLoggerMiddleware := middleware.RequestLoggerMiddleware()
	appLocaleMiddleware := middleware.AppLocaleMiddleware(cfg.Bundle)
	routerWithDefaultMiddlewares := cfg.App.Group("", requestLoggerMiddleware, appLocaleMiddleware)

	// Health Route
	healthRoute := delivery.NewHealtRoute(routerWithDefaultMiddlewares)
	healthRoute.Setup()

	api := routerWithDefaultMiddlewares.Group("/api")

	// Setup Route
	throttleStorage := fiberredis.NewFromConnection(cfg.Redis)
	routeGroup := delivery.RouteGroup{}

	userRoute := delivery.NewUserRoute(api, userHandler, throttleStorage, permissionAccessStorage, session)
	accessRoute := delivery.NewRoleAccessRoute(api, accessHandler, throttleStorage, permissionAccessStorage, session)
	routeGroup.Register(userRoute, accessRoute)

	// Init
	routeGroup.Wire()
}
