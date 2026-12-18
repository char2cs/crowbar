package runner

import (
	"github.com/gin-gonic/gin"

	mcproute "github.com/char2cs/crowbar/api/internal/api/route/capability/runner/internal/mcp"
)

const (
	hookPath = "/spaces/:id/runners/:segid/hooks/:provider/:event"
)

func Register(
	rg *gin.RouterGroup,
	mcp MCP,
	hooks Hooks,
	answers Answers,
) {
	mcproute.Register(rg, mcp)
	rg.POST(hookPath, serveHook(hooks, answers))
}
