package middleware

import (
	"time"

	"backend-assignment/internal/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Logger is a request-logging middleware using zap structured logging.
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		clientIP := c.ClientIP()
		method := c.Request.Method
		reqID, _ := c.Get("request_id")

		if utils.Logger != nil {
			utils.Logger.Info("request completed",
				zap.String("request_id", reqIDStr(reqID)),
				zap.Int("status", status),
				zap.String("method", method),
				zap.String("path", path),
				zap.String("query", query),
				zap.String("client_ip", clientIP),
				zap.Duration("latency", latency),
				zap.Int("body_size", c.Writer.Size()),
			)
		}
	}
}

func reqIDStr(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
