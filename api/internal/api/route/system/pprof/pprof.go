package pprof

import (
	"net/http"
	stdpprof "net/http/pprof"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const (
	routePattern       = "/debug/pprof/*rest"
	msgLocalSocketOnly = "pprof is only served over the local socket"
	pathCmdline        = "/cmdline"
	pathProfile        = "/profile"
	pathSymbol         = "/symbol"
	pathTrace          = "/trace"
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

func profileHandler(
	rest string,
) http.HandlerFunc {
	switch rest {
	case pathCmdline:
		return stdpprof.Cmdline
	case pathProfile:
		return stdpprof.Profile
	case pathSymbol:
		return stdpprof.Symbol
	case pathTrace:
		return stdpprof.Trace
	default:
		return stdpprof.Index
	}
}
