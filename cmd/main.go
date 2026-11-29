package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/canonflow/backend-starter/internal/app"
	_ "github.com/canonflow/backend-starter/internal/app"
	appContext "github.com/canonflow/backend-starter/internal/app/context"
	"github.com/canonflow/backend-starter/internal/config"
	_ "github.com/canonflow/backend-starter/internal/config"
	"github.com/canonflow/backend-starter/lang"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

func PrintRoutes(app *fiber.App) {
	routes := app.GetRoutes(true) // true = filter out middleware-registered routes

	for _, route := range routes {
		fmt.Printf("%-6s %s\n", route.Method, route.Path)
	}
}

func main() {
	fiberApp := app.NewFiber()
	db := app.NewDatabase(config.Get[string](config.DBDriver), appContext.GetLogger())
	redisClient := app.NewRedis(appContext.GetLogger())

	appHost := config.Get[string](config.AppHost)
	appPort := config.Get[string](config.AppPort)

	// Load Language(s)
	bundle, err := lang.New(config.Get[string](config.AppFallbackLocale))
	if err != nil {
		appContext.GetLogger().Error("Server Error",
			zap.String("__context__", "__main__"),
			zap.String("error", err.Error()),
		)
	}

	app.Bootstrap(&app.BootstrapConfig{
		DB:     db,
		App:    fiberApp,
		Redis:  redisClient,
		Bundle: bundle,
	})

	// Print All Routes
	if config.Get[string](config.AppEnv) == "development" && !fiber.IsChild() {
		PrintRoutes(fiberApp)
	}

	go func() {
		if err := fiberApp.Listen(appHost+":"+appPort, fiber.ListenConfig{
			EnablePrefork: config.Get[bool](config.FiberPreforkEnabled),
		}); err != nil {
			if !fiber.IsChild() {
				appContext.GetLogger().Error("Server Error",
					zap.String("__context__", "__main__"),
					zap.String("error", err.Error()),
				)
			}
		}
	}()

	// Block until an interrupt/terminate signal is received
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	if !fiber.IsChild() {
		appContext.GetLogger().Info("Server Error",
			zap.String("__context__", "__main__"),
			zap.String("error", err.Error()),
		)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := fiberApp.ShutdownWithContext(ctx); err != nil {
		appContext.GetLogger().Fatal("Forced Shutdown!!!",
			zap.String("__context__", "__main__"),
			zap.String("error", err.Error()),
		)
	}

	if !fiber.IsChild() {
		appContext.GetLogger().Info("Server exited gracefully",
			zap.String("__context__", "__main__"),
		)
	}
}
