package lsp

import (
	"github.com/gin-gonic/gin"

	lspaccess "github.com/char2cs/crowbar/api/internal/app/access/lsp"
)

const restartPath = "/restart"

func mountLifecycle(
	rg *gin.RouterGroup,
	lifecycle lspaccess.Lifecycle,
) {
	rg.POST(restartPath, restart(lifecycle))
}

func restart(lifecycle lspaccess.Lifecycle) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindRequest[pathRequest](c)
		if !ok {
			return
		}
		serverStatus, err := lifecycle.Restart(c.Request.Context(), threadID(c), req.Path)
		writeValue(c, serverStatus, err)
	}
}
