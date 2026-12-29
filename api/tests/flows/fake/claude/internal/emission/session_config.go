package emission

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/host"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/mcp"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/terminal"
)

type SessionConfig struct {
	ID      string
	Cwd     string
	Home    host.Home
	Script  fake.Script
	Emitter Emitter
	Screen  *terminal.Screen
	Sleeper host.Sleeper
	Input   *terminal.Input
	Line    *terminal.InputLine
	MCP     *mcp.MCPClient
}
