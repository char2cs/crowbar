package decoration

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const (
	decorationsPath = "/decorations"
	spaceParam      = "id"
)

func Register(
	rg *gin.RouterGroup,
	access Snapshotter,
) {
	rg.GET(decorationsPath, snapshotHandler(access))
}

func snapshotHandler(access Snapshotter) gin.HandlerFunc {
	return func(c *gin.Context) {
		view, err := access.Snapshot(c.Request.Context(), c.Param(spaceParam))
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, view)
	}
}
