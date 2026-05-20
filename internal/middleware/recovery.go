package middleware

import (
	"net/http"

	"backend-assignment/internal/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Recovery is a panic-recovery middleware that logs panics and returns 500.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				reqID, _ := c.Get("request_id")
				if utils.Logger != nil {
					utils.Logger.Error("panic recovered",
						zap.Any("error", err),
						zap.String("request_id", reqIDStr(reqID)),
						zap.String("path", c.Request.URL.Path),
						zap.String("method", c.Request.Method),
					)
				}
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"success": false,
					"error":   "Internal server error",
				})
			}
		}()
		c.Next()
	}
}
