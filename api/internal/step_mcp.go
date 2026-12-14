package internal

import (
	"github.com/char2cs/crowbar/api/internal/core/metadata"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

func openMCP(
	_ env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	in.mcp = mcp.New(metadata.GetVersion())
	return in, nil, nil
}
