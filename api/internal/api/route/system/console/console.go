package console

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/core/logring"
)

const logsRoute = "/console/logs"

func Register(
	rg *gin.RouterGroup,
	logs logring.Ring,
) {
	ringInjected := logs != nil
	if !ringInjected {
		return
	}
	rg.GET(logsRoute, handler{ring: logs}.serve)
}
