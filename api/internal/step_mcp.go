package internal

import (
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func openMCP(
	e stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	in.Mcp = mcp.New(e.Version)
	return in, nil, nil
}
