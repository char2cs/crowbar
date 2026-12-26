package middleware

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const SlowRequest = 2 * time.Second

func Logger(
	heldOpen string,
	slow time.Duration,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.HasSuffix(c.Request.URL.Path, "/ws") ||
			strings.EqualFold(c.Request.Header.Get("Upgrade"), "websocket") {
			c.Next()
			return
		}
		start := time.Now()
		c.Next()
		took := time.Since(start)
		status := c.Writer.Status()
		attrs := []any{
			"component", "http", "method", c.Request.Method,
			"path", c.Request.URL.Path, "status", status, "took", took,
		}
		ctx := c.Request.Context()
		if status >= http.StatusInternalServerError && ctx.Err() != nil {
			slog.DebugContext(ctx, "http: client went away", attrs...)
			return
		}
		if errs := c.Errors.Errors(); len(errs) > 0 && status >= http.StatusInternalServerError {
			slog.ErrorContext(ctx, "http: request failed", append(attrs, "err", strings.Join(errs, "; "))...)
			return
		}
		switch {
		case status >= http.StatusInternalServerError:
			slog.ErrorContext(ctx, "http: request failed", attrs...)
		case took >= slow && c.FullPath() != heldOpen:
			slog.WarnContext(ctx, "http: slow request", attrs...)
		default:
			slog.DebugContext(ctx, "http: request", attrs...)
		}
	}
}
