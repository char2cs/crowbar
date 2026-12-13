package file

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
)

func treeHandler(viewer fileaccess.Viewer) gin.HandlerFunc {
	return func(c *gin.Context) {
		nodes, err := viewer.Tree(c.Request.Context(), fileID(c), c.DefaultQuery(pathQuery, rootDir))
		if err != nil {
			response.Fail(c, err)
			return
		}
		if nodes == nil {
			nodes = []fileaccess.Node{}
		}
		response.WriteQueryOK(c, nodes)
	}
}
