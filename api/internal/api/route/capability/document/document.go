package document

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
)

const contentPath = "/documents/content"

const (
	workspaceQuery = "workspace"
	spaceQuery     = "space"
	folderQuery    = "folder"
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
	spaceID string,
	folderID string,
	path string,
) documentview.Ref {
	if threadID == "" && spaceID == "" && folderID == "" {
		return documentview.Ref{Path: path}
	}
	return documentview.Ref{
		Authority: documentview.AuthorityWorkspace, ThreadID: threadID, SpaceID: spaceID, FolderID: folderID, Path: path,
	}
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
