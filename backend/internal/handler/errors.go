package handler

import (
	"log/slog"
	"net/http"

	"hrbust-nekohub/internal/middleware"

	"github.com/gin-gonic/gin"
)

// serverError logs the underlying error and returns a generic message with the
// request id, so internal details never leak to clients.
func serverError(c *gin.Context, err error) {
	requestID := middleware.GetRequestID(c)
	slog.Error("handler failed",
		"request_id", requestID,
		"path", c.FullPath(),
		"error", err,
	)
	c.JSON(http.StatusInternalServerError, gin.H{
		"error":      "服务器内部错误，请稍后重试",
		"request_id": requestID,
	})
}
