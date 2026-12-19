package session

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/request"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	lspaccess "github.com/char2cs/crowbar/api/internal/app/access/lsp"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

const (
	didClosePath     = "/didClose"
	diagnosticsPath  = "/diagnostics"
	statusPath       = "/status"
	pathQuery        = "path"
	pathRequiredText = "path is required"
)

func MountObserver(
	rg *gin.RouterGroup,
	observer lspaccess.Observer,
) {
	rg.POST(didClosePath, didClose(observer))
	rg.GET(diagnosticsPath, diagnostics(observer))
	rg.GET(statusPath, status(observer))
}

func didClose(observer lspaccess.Observer) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := request.Bind[request.Path](c)
		if !ok {
			return
		}
		err := observer.DidClose(c.Request.Context(), request.ThreadID(c), req.Path)
		request.Value(c, syncOK{OK: true}, err)
	}
}

func diagnostics(observer lspaccess.Observer) gin.HandlerFunc {
	return func(c *gin.Context) {
		diags, err := observer.Diagnostics(c.Request.Context(), request.ThreadID(c))
		request.Value(c, domlsp.DiagnosticsEvent{WsID: request.ThreadID(c), Diagnostics: diags}, err)
	}
}

func status(observer lspaccess.Observer) gin.HandlerFunc {
	return func(c *gin.Context) {
		filePath := c.Query(pathQuery)
		if filePath == "" {
			response.WriteErr(c, http.StatusBadRequest, pathRequiredText)
			return
		}
		serverStatus, err := observer.Status(c.Request.Context(), request.ThreadID(c), filePath)
		request.Value(c, serverStatus, err)
	}
}
