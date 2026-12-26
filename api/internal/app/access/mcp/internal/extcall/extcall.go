package extcall

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/frame"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type Extcall interface {
	Call(
		ctx context.Context,
		call frame.Call,
		name string,
		args json.RawMessage,
	) (
		text string,
		images []mcp.Image,
		err error,
	)
	Instructions(
		ctx context.Context,
		server string,
	) (
		string,
		error,
	)
}
