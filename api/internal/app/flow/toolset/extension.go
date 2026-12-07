package toolset

import "github.com/char2cs/crowbar/api/internal/engine/mcp"

type Extension struct {
	ID      string
	Enabled bool
	Granted bool
	Tools   []mcp.Tool
}

func (e Extension) served() bool {
	return e.Enabled && e.Granted && len(e.Tools) > 0
}
