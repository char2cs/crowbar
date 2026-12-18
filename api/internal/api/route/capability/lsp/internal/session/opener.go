package session

import (
	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/request"
	lspaccess "github.com/char2cs/crowbar/api/internal/app/access/lsp"
)

const (
	didOpenPath   = "/didOpen"
	didChangePath = "/didChange"
	didSavePath   = "/didSave"
)

func MountOpener(
	rg *gin.RouterGroup,
	opener lspaccess.Opener,
) {
	rg.POST(didOpenPath, didOpen(opener))
	rg.POST(didChangePath, didChange(opener))
	rg.POST(didSavePath, didSave(opener))
}

func didOpen(opener lspaccess.Opener) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[didOpenRequest](c)
		if !ok {
			return
		}
		err := opener.DidOpen(c.Request.Context(), request.ThreadID(c), req.Path, req.LanguageID, req.Text)
		request.Value(c, syncOK{OK: true}, err)
	}
}

func didChange(opener lspaccess.Opener) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[didChangeRequest](c)
		if !ok {
			return
		}
		err := opener.DidChange(c.Request.Context(), request.ThreadID(c), req.Path, req.Text)
		request.Value(c, syncOK{OK: true}, err)
	}
}

func didSave(opener lspaccess.Opener) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[request.Path](c)
		if !ok {
			return
		}
		err := opener.DidSave(c.Request.Context(), request.ThreadID(c), req.Path)
		request.Value(c, syncOK{OK: true}, err)
	}
}
