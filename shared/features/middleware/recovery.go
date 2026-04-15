package middleware

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/maikel.angueira/go-ms/shared/utils/response"
)

// Recovery returns a GIN middleware for panic recovery.
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return gin.CustomRecovery(func(ctx *gin.Context, err any) {
		logger.Error("panic recovered",
			slog.String("path", ctx.Request.URL.Path),
			slog.String("method", ctx.Request.Method),
			slog.Any("error", err),
		)

		response.InternalError(ctx, "internal server error")
	})
}