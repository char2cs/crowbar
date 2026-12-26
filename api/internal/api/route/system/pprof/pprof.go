package pprof

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const (
	routePattern       = "/debug/pprof/*rest"
	msgLocalSocketOnly = "pprof is only served over the local socket"
)

func Mount(
	router *gin.Engine,
) {
	router.GET(routePattern, serve)
	router.POST(routePattern, serve)
}

func serve(
	c *gin.Context,
) {
	if c.Request.TLS != nil {
		response.WriteErr(c, http.StatusForbidden, msgLocalSocketOnly)
		return
	}
	profileHandler(c.Param("rest"))(c.Writer, c.Request)
}
