package mcp

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const (
	eventStreamType = "text/event-stream"
	noticeEvent     = "message"
)

func streamMCP(access MCP) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := newRequest(c)
		if !ok {
			return
		}
		notices, err := access.Stream(c.Request.Context(), req)
		if err != nil {
			response.FailLive(c, err)
			return
		}
		c.Header("Content-Type", eventStreamType)
		c.Status(http.StatusOK)
		c.Writer.Flush()
		forward(c, notices)
	}
}

func forward(
	c *gin.Context,
	notices <-chan []byte,
) {
	for {
		notice, open := next(c.Request.Context(), notices)
		if !open {
			return
		}
		c.SSEvent(noticeEvent, string(notice))
		c.Writer.Flush()
	}
}

func next(
	ctx context.Context,
	notices <-chan []byte,
) (
	notice []byte,
	open bool,
) {
	select {
	case <-ctx.Done():
		return nil, false
	case notice, open = <-notices:
		return notice, open
	}
}
