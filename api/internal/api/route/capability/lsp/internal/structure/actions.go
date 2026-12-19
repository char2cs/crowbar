package structure

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/request"
	lspaccess "github.com/char2cs/crowbar/api/internal/app/access/lsp"
)

const (
	codeActionPath      = "/codeAction"
	codeLensPath        = "/codeLens"
	codeLensResolvePath = "/codeLensResolve"
)

func MountActions(
	rg *gin.RouterGroup,
	actions lspaccess.Actions,
) {
	rg.POST(codeActionPath, codeAction(actions))
	rg.POST(codeLensPath, codeLens(actions))
	rg.POST(codeLensResolvePath, codeLensResolve(actions))
}

func codeAction(actions lspaccess.Actions) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[request.Range](c)
		if !ok {
			return
		}
		raw, err := actions.CodeAction(c.Request.Context(), request.ThreadID(c), req.Path, req.Range, req.Diagnostics)
		request.Raw(c, raw, err)
	}
}

func codeLens(actions lspaccess.Actions) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[request.Path](c)
		if !ok {
			return
		}
		raw, err := actions.CodeLens(c.Request.Context(), request.ThreadID(c), req.Path)
		request.Raw(c, raw, err)
	}
}

func codeLensResolve(actions lspaccess.Actions) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[codeLensResolveRequest](c)
		if !ok {
			return
		}
		raw, err := actions.CodeLensResolve(c.Request.Context(), request.ThreadID(c), req.Path, req.Lens)
		request.Raw(c, raw, err)
	}
}
