package lsp

import (
	"github.com/gin-gonic/gin"

	lspaccess "github.com/char2cs/crowbar/api/internal/app/access/lsp"
)

const (
	highlightPath      = "/semanticTokens"
	highlightRangePath = "/semanticTokensRange"
	documentSymbolPath = "/documentSymbol"
)

func mountOutline(
	rg *gin.RouterGroup,
	outline lspaccess.Outline,
) {
	rg.POST(highlightPath, semanticTokens(outline))
	rg.POST(highlightRangePath, semanticTokensRange(outline))
	rg.POST(documentSymbolPath, documentSymbol(outline))
}

func semanticTokens(outline lspaccess.Outline) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindRequest[semanticTokensRequest](c)
		if !ok {
			return
		}
		raw, err := outline.SemanticTokens(c.Request.Context(), threadID(c), req.Path, req.PreviousResultID)
		writeRaw(c, raw, err)
	}
}

func semanticTokensRange(outline lspaccess.Outline) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindRequest[rangeRequest](c)
		if !ok {
			return
		}
		raw, err := outline.SemanticTokensRange(c.Request.Context(), threadID(c), req.Path, req.Range)
		writeRaw(c, raw, err)
	}
}

func documentSymbol(outline lspaccess.Outline) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindRequest[pathRequest](c)
		if !ok {
			return
		}
		raw, err := outline.DocumentSymbol(c.Request.Context(), threadID(c), req.Path)
		writeRaw(c, raw, err)
	}
}
