package file

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/file/internal/change"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
)

const (
	filesPath  = "/files"
	treePath   = "/files/tree"
	idParam    = "id"
	pathQuery  = "path"
	rootDir    = "."
	typeDir    = "dir"
	typeDirAlt = "directory"
)

const (
	pathRequiredMsg = "path is required"
)

func Register(
	rg *gin.RouterGroup,
	viewer fileaccess.Viewer,
	maker fileaccess.Maker,
	changer fileaccess.Changer,
) {
	rg.GET(treePath, treeHandler(viewer))
	rg.POST(filesPath, createHandler(maker))
	change.Register(rg, changer)
	rg.DELETE(filesPath, deleteHandler(changer))
}

func bindBody[Body any](c *gin.Context) (
	body Body,
	ok bool,
) {
	if err := c.ShouldBindJSON(&body); err != nil {
		response.WriteErr(c, http.StatusBadRequest, err.Error())
		return body, false
	}
	return body, true
}

func fileID(c *gin.Context) string {
	return c.Param(idParam)
}
