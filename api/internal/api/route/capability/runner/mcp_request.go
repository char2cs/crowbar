package runner

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	mcpaccess "github.com/char2cs/crowbar/api/internal/app/access/mcp"
)

const (
	authorizationHeader = "Authorization"
	bearerPrefix        = "Bearer "
	sessionHeader       = "Mcp-Session-Id"
	runnerParam         = "segid"
	serverParam         = "server"
)

func newRequest(c *gin.Context) (
	req mcpaccess.DispatchRequest,
	ok bool,
) {
	token, bearer := strings.CutPrefix(c.GetHeader(authorizationHeader), bearerPrefix)
	if !bearer || token == "" {
		response.WriteErr(c, http.StatusUnauthorized, tokenRefusedMessage)
		return req, false
	}
	return mcpaccess.DispatchRequest{
		Token:     token,
		Owner:     c.Param(runnerParam),
		Server:    c.Param(serverParam),
		SessionID: c.GetHeader(sessionHeader),
	}, true
}
