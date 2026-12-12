package toolset

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

func mcpTools(
	tools []domain.Tool,
) (
	converted []mcp.Tool,
) {
	for _, held := range tools {
		converted = append(converted, mcp.Tool(held))
	}
	return converted
}
