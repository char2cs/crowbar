package system

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/core/perf"
)

const (
	browseRoute = "/system/browse"
	perfRoute   = "/system/perf"
)

func Register(
	rg *gin.RouterGroup,
	ring *perf.Ring,
) {
	h := perfHandler{ring: ring}
	rg.GET(browseRoute, Browse)
	rg.GET(perfRoute, h.get)
	rg.POST(perfRoute, h.set)
}
