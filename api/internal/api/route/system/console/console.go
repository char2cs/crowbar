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
	rg.GET(logsRoute, handler{ring: logs}.serve)
}
