package document

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	access "github.com/char2cs/crowbar/api/internal/app/access/document"
)

const contentPath = "/documents/content"

const (
	workspaceQuery = "workspace"
	pathQuery      = "path"
)

const pathRequiredMsg = "path is required"

func Register(
	rg *gin.RouterGroup,
	reader Reader,
	writer Writer,
) {
	rg.GET(contentPath, readHandler(reader))
	rg.PUT(contentPath, writeHandler(writer))
}

func targetOf(
	threadID string,
	path string,
) access.Ref {
	if threadID == "" {
		return access.Ref{Path: path}
	}
	return access.Ref{Authority: access.AuthorityWorkspace, ThreadID: threadID, Path: path}
}

func requirePath(
	c *gin.Context,
	path string,
) bool {
	if path != "" {
		return true
	}
	response.WriteErr(c, http.StatusBadRequest, pathRequiredMsg)
	return false
}
