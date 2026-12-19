package toolset

import (
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

func coreTools() []mcp.Tool {
	tools := []mcp.Tool{setChatTitle(), listFolders(), getChatLog()}
	return append(tools, browserTools()...)
}
