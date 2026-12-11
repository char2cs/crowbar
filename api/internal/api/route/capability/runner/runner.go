package runner

import "github.com/gin-gonic/gin"

const (
	mcpPath  = "/runners/:segid/mcp/:server"
	hookPath = "/spaces/:id/runners/:segid/hooks/:provider/:event"
)

func Register(
	rg *gin.RouterGroup,
	mcp MCP,
	hooks Hooks,
	answers Answers,
) {
	rg.POST(mcpPath, postMCP(mcp))
	rg.GET(mcpPath, streamMCP(mcp))
	rg.POST(hookPath, serveHook(hooks, answers))
}
