package lsp

import (
	"github.com/gin-gonic/gin"

	lspaccess "github.com/char2cs/crowbar/api/internal/app/access/lsp"
)

const (
	didOpenPath   = "/didOpen"
	didChangePath = "/didChange"
	didSavePath   = "/didSave"
)

func mountOpener(
	rg *gin.RouterGroup,
	opener lspaccess.Opener,
) {
	rg.POST(didOpenPath, didOpen(opener))
	rg.POST(didChangePath, didChange(opener))
	rg.POST(didSavePath, didSave(opener))
}

func didOpen(opener lspaccess.Opener) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindRequest[didOpenRequest](c)
		if !ok {
			return
		}
		err := opener.DidOpen(c.Request.Context(), threadID(c), req.Path, req.LanguageID, req.Text)
		writeValue(c, syncOK{OK: true}, err)
	}
}

func didChange(opener lspaccess.Opener) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindRequest[didChangeRequest](c)
		if !ok {
			return
		}
		err := opener.DidChange(c.Request.Context(), threadID(c), req.Path, req.Text)
		writeValue(c, syncOK{OK: true}, err)
	}
}

func didSave(opener lspaccess.Opener) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindRequest[pathRequest](c)
		if !ok {
			return
		}
		err := opener.DidSave(c.Request.Context(), threadID(c), req.Path)
		writeValue(c, syncOK{OK: true}, err)
	}
}
