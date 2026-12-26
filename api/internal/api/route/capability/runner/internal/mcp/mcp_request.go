package mcp

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/model/mcpview"
)

const (
	authorizationHeader = "Authorization"
	bearerPrefix        = "Bearer "
	sessionHeader       = "Mcp-Session-Id"
	runnerParam         = "segid"
	serverParam         = "server"
)

func newRequest(c *gin.Context) (
	req mcpview.Request,
	ok bool,
) {
	token, bearer := strings.CutPrefix(c.GetHeader(authorizationHeader), bearerPrefix)
	if !bearer || token == "" {
		response.WriteErr(c, http.StatusUnauthorized, tokenRefusedMessage)
		return req, false
	}
	return mcpview.Request{
		Token:     token,
		Owner:     c.Param(runnerParam),
		Server:    c.Param(serverParam),
		SessionID: c.GetHeader(sessionHeader),
	}, true
}
