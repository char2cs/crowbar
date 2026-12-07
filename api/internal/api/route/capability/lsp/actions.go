package lsp

import (
	"github.com/gin-gonic/gin"

	lspaccess "github.com/char2cs/crowbar/api/internal/app/access/lsp"
)

const (
	codeActionPath      = "/codeAction"
	codeLensPath        = "/codeLens"
	codeLensResolvePath = "/codeLensResolve"
)

func mountActions(
	rg *gin.RouterGroup,
	actions lspaccess.Actions,
) {
	rg.POST(codeActionPath, codeAction(actions))
	rg.POST(codeLensPath, codeLens(actions))
	rg.POST(codeLensResolvePath, codeLensResolve(actions))
}

func codeAction(actions lspaccess.Actions) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindRequest[rangeRequest](c)
		if !ok {
			return
		}
		raw, err := actions.CodeAction(c.Request.Context(), threadID(c), req.Path, req.Range, req.Diagnostics)
		writeRaw(c, raw, err)
	}
}

func codeLens(actions lspaccess.Actions) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindRequest[pathRequest](c)
		if !ok {
			return
		}
		raw, err := actions.CodeLens(c.Request.Context(), threadID(c), req.Path)
		writeRaw(c, raw, err)
	}
}

func codeLensResolve(actions lspaccess.Actions) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindRequest[codeLensResolveRequest](c)
		if !ok {
			return
		}
		raw, err := actions.CodeLensResolve(c.Request.Context(), threadID(c), req.Path, req.Lens)
		writeRaw(c, raw, err)
	}
}
