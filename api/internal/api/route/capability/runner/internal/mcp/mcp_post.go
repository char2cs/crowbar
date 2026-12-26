package mcp

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const (
	jsonContentType = "application/json"
	emptyBodyMsg    = "body must carry a json-rpc message"
)

func postMCP(access MCP) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := newRequest(c)
		if !ok {
			return
		}
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		if len(body) == 0 {
			response.WriteErr(c, http.StatusBadRequest, emptyBodyMsg)
			return
		}
		req.Body = body
		resp, err := access.Runner(c.Request.Context(), req)
		if err != nil {
			response.FailLive(c, err)
			return
		}
		if !resp.Send {
			c.Status(http.StatusAccepted)
			c.Writer.WriteHeaderNow()
			return
		}
		if resp.SessionID != "" {
			c.Header(sessionHeader, resp.SessionID)
		}
		c.Data(http.StatusOK, jsonContentType, resp.Body)
	}
}
