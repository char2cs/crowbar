package view

import (
	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func Tools(
	declared []registry.Tool,
) (
	tools []extensionview.Tool,
) {
	tools = make([]extensionview.Tool, 0, len(declared))
	for _, item := range declared {
		tools = append(tools, extensionview.Tool{Name: item.Name, Description: item.Description})
	}
	return tools
}
