package navigation

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/navigation"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
)

const (
	definitionPath = "/definition"
	referencesPath = "/references"
	renamePath     = "/rename"
)

func MountNavigator(
	rg *gin.RouterGroup,
	navigator navigation.Navigator,
) {
	rg.POST(definitionPath, positionLocations(navigator.Definition))
	rg.POST(referencesPath, positionLocations(navigator.References))
	rg.POST(renamePath, rename(navigator))
}

func positionLocations(
	call func(
		ctx context.Context,
		threadID string,
		filePath string,
		pos span.Position,
	) ([]span.Location, error),
) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[request.Position](c)
		if !ok {
			return
		}
		locations, err := call(c.Request.Context(), request.ThreadID(c), req.Path, req.Position)
		request.Locations(c, locations, err)
	}
}

func rename(navigator navigation.Navigator) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[renameRequest](c)
		if !ok {
			return
		}
		edit, err := navigator.Rename(c.Request.Context(), request.ThreadID(c), req.Path, req.Position, req.NewName)
		request.Value(c, edit, err)
	}
}
