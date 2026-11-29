package facade

import (
	"context"

	appContext "github.com/canonflow/backend-starter/internal/app/context"
	"github.com/canonflow/backend-starter/lang"
)

func Trans(ctx context.Context, key string, replace ...lang.Replace) string {
	return appContext.TranslatorFromContext(ctx).Get(key, replace...)
}
