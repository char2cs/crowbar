package internal

import (
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

func openMCP(
	e env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	in.mcp = mcp.New(e.version)
	return in, nil, nil
}
