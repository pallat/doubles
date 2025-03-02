package fake

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func InternalServerErrorLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if http.StatusInternalServerError == c.Writer.Status() {
			slog.ErrorContext(c.Request.Context(), "internal server error")
		}
	}
}
