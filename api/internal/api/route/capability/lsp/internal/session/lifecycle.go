package session

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/request"
	lspaccess "github.com/char2cs/crowbar/api/internal/app/access/lsp"
)

const restartPath = "/restart"

func MountLifecycle(
	rg *gin.RouterGroup,
	lifecycle lspaccess.Lifecycle,
) {
	rg.POST(restartPath, restart(lifecycle))
}

func restart(lifecycle lspaccess.Lifecycle) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[request.Path](c)
		if !ok {
			return
		}
		serverStatus, err := lifecycle.Restart(c.Request.Context(), request.ThreadID(c), req.Path)
		request.Value(c, serverStatus, err)
	}
}
