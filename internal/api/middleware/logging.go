package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
)

func RequestLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery
		method := c.Request.Method

		c.Next()

		if raw != "" {
			path = path + "?" + raw
		}

		log := LoggerFromContext(c)
		status := c.Writer.Status()
		// The UI polls sync status every couple of seconds; keep successful polls out of info logs.
		ev := log.Info()
		if status < 400 && method == "GET" && c.Request.URL.Path == "/api/sync/status" {
			ev = log.Debug()
		}
		ev.
			Str("method", method).
			Str("path", path).
			Int("status", status).
			Dur("latency", time.Since(start)).
			Str("client_ip", c.ClientIP()).
			Msg("request")
	}
}
