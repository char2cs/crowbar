package mcp

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type DispatchCore interface {
	Call(
		ctx context.Context,
		caller DispatchCaller,
		name string,
		args json.RawMessage,
	) (
		text string,
		images []mcp.Image,
		err error,
	)
}
