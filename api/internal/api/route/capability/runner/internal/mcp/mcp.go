package mcp

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/app/model/mcpview"
)

const (
	mcpPath             = "/runners/:segid/mcp/:server"
	tokenRefusedMessage = "invalid runner token"
)

func Register(
	rg *gin.RouterGroup,
	access MCP,
) {
	rg.POST(mcpPath, postMCP(access))
	rg.GET(mcpPath, streamMCP(access))
}

type MCP interface {
	Runner(
		ctx context.Context,
		req mcpview.Request,
	) (
		mcpview.Response,
		error,
	)
	Stream(
		ctx context.Context,
		req mcpview.Request,
	) (
		<-chan []byte,
		error,
	)
}
