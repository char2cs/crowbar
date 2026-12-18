package emission

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/host"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/mcp"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/terminal"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

type SessionConfig struct {
	ID      string
	Cwd     string
	Home    host.Home
	Script  script.Script
	Emitter Emitter
	Screen  *terminal.Screen
	Sleeper host.Sleeper
	Input   *terminal.Input
	MCP     *mcp.MCPClient
}
