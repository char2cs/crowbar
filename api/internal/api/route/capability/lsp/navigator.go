package lsp

import (
	"context"

	"github.com/gin-gonic/gin"

	lspaccess "github.com/char2cs/crowbar/api/internal/app/access/lsp"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

const (
	definitionPath = "/definition"
	referencesPath = "/references"
	renamePath     = "/rename"
)

func mountNavigator(
	rg *gin.RouterGroup,
	navigator lspaccess.Navigator,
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
		pos domlsp.Position,
	) ([]domlsp.Location, error),
) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindRequest[positionRequest](c)
		if !ok {
			return
		}
		locations, err := call(c.Request.Context(), threadID(c), req.Path, req.Position)
		writeLocations(c, locations, err)
	}
}

func rename(navigator lspaccess.Navigator) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindRequest[renameRequest](c)
		if !ok {
			return
		}
		edit, err := navigator.Rename(c.Request.Context(), threadID(c), req.Path, req.Position, req.NewName)
		writeValue(c, edit, err)
	}
}
