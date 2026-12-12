package engine

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type Container struct {
	Agents     *agent.Agent
	Extensions *extension.Extension
	Workbench  Workbench
	MCP        *mcp.Engine
	Bus        *bus.Bus
}
