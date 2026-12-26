package trace

import (
	"github.com/char2cs/crowbar/api/internal/domain/trace"

	"github.com/gin-gonic/gin"
)

const Header = "X-Trace-Id"

func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := incoming(c.GetHeader(Header))
		c.Request = c.Request.WithContext(trace.WithID(c.Request.Context(), id))
		c.Header(Header, id.String())
		c.Next()
	}
}
