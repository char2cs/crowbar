package lsp

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/assistance"
)

const (
	codeActionPath      = "/codeAction"
	codeLensPath        = "/codeLens"
	codeLensResolvePath = "/codeLensResolve"
)

func mountActions(
	rg *gin.RouterGroup,
	actions assistance.Actions,
) {
	rg.POST(codeActionPath, codeAction(actions))
	rg.POST(codeLensPath, codeLens(actions))
	rg.POST(codeLensResolvePath, codeLensResolve(actions))
}

func codeAction(actions assistance.Actions) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[request.Range](c)
		if !ok {
			return
		}
		raw, err := actions.CodeAction(c.Request.Context(), request.ThreadID(c), req.Path, req.Range, req.Diagnostics)
		request.Raw(c, raw, err)
	}
}

func codeLens(actions assistance.Actions) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[request.Path](c)
		if !ok {
			return
		}
		raw, err := actions.CodeLens(c.Request.Context(), request.ThreadID(c), req.Path)
		request.Raw(c, raw, err)
	}
}

func codeLensResolve(actions assistance.Actions) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[codeLensResolveRequest](c)
		if !ok {
			return
		}
		raw, err := actions.CodeLensResolve(c.Request.Context(), request.ThreadID(c), req.Path, req.Lens)
		request.Raw(c, raw, err)
	}
}
