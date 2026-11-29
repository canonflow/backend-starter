package facade

import (
	"context"

	appContext "github.com/canonflow/backend-starter/internal/app/context"
	"go.uber.org/zap/zapcore"
)

// For recording debugging messages [-1]
func LogDebug(ctx context.Context, message string, additional ...zapcore.Field) {
	appContext.LoggerFromContext(ctx).Debug(message, additional...)
}

// Normal application events [0]
func LogInfo(ctx context.Context, message string, additional ...zapcore.Field) {
	appContext.LoggerFromContext(ctx).Info(message, additional...)
}

// Potential problems worth attention [1]
func LogWarn(ctx context.Context, message string, additional ...zapcore.Field) {
	appContext.LoggerFromContext(ctx).Warn(message, additional...)
}

// Unexpected error conditions [2]
func LogError(ctx context.Context, message string, additional ...zapcore.Field) {
	appContext.LoggerFromContext(ctx).Error(message, additional...)
}

// Calls `panic()` in development but logs an error in production [3]
func LogDPanic(ctx context.Context, message string, additional ...zapcore.Field) {
	appContext.LoggerFromContext(ctx).DPanic(message, additional...)
}

// Calls `panic()` after logging an error [4]
func LogPanic(ctx context.Context, message string, additional ...zapcore.Field) {
	appContext.LoggerFromContext(ctx).Panic(message, additional...)
}

// Calls `os.Exit(1)` after logging an error [5]
func LogFatal(ctx context.Context, message string, additional ...zapcore.Field) {
	appContext.LoggerFromContext(ctx).Error(message, additional...)
}
