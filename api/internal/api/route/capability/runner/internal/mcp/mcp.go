package mcp

import (
	"context"

	"github.com/gin-gonic/gin"

	mcpaccess "github.com/char2cs/crowbar/api/internal/app/access/mcp"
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
		req mcpaccess.DispatchRequest,
	) (
		mcpaccess.DispatchResponse,
		error,
	)
	Stream(
		ctx context.Context,
		req mcpaccess.DispatchRequest,
	) (
		<-chan []byte,
		error,
	)
}
