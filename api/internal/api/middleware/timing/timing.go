package timing

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/core/perf"
)

const serverTimingHeader = "Server-Timing"

func Middleware(
	ring *perf.Ring,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !ring.Enabled() {
			c.Next()
			return
		}
		w := &timingWriter{ResponseWriter: c.Writer, start: time.Now()}
		c.Writer = w

		c.Next()

		w.stamp()

		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		ring.Record(fmt.Sprintf("http.%s %s", c.Request.Method, route), time.Since(w.start))
	}
}
