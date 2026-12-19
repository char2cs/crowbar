package toolset

import (
	"github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

func mcpTools(
	tools []tool.Tool,
) (
	converted []mcp.Tool,
) {
	for _, held := range tools {
		converted = append(converted, mcp.Tool(held))
	}
	return converted
}
