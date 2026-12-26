package lsp

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/navigation"
)

const (
	highlightPath      = "/semanticTokens"
	highlightRangePath = "/semanticTokensRange"
	documentSymbolPath = "/documentSymbol"
)

func mountOutline(
	rg *gin.RouterGroup,
	outline navigation.Outline,
) {
	rg.POST(highlightPath, semanticTokens(outline))
	rg.POST(highlightRangePath, semanticTokensRange(outline))
	rg.POST(documentSymbolPath, documentSymbol(outline))
}

func semanticTokens(outline navigation.Outline) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[semanticTokensRequest](c)
		if !ok {
			return
		}
		raw, err := outline.SemanticTokens(c.Request.Context(), request.ThreadID(c), req.Path, req.PreviousResultID)
		request.Raw(c, raw, err)
	}
}

func semanticTokensRange(outline navigation.Outline) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[request.Range](c)
		if !ok {
			return
		}
		raw, err := outline.SemanticTokensRange(c.Request.Context(), request.ThreadID(c), req.Path, req.Range)
		request.Raw(c, raw, err)
	}
}

func documentSymbol(outline navigation.Outline) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[request.Path](c)
		if !ok {
			return
		}
		raw, err := outline.DocumentSymbol(c.Request.Context(), request.ThreadID(c), req.Path)
		request.Raw(c, raw, err)
	}
}
