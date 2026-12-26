package port

import (
	"context"
	"encoding/json"

	internalcaller "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type Core interface {
	Call(
		ctx context.Context,
		caller internalcaller.Caller,
		name string,
		args json.RawMessage,
	) (
		text string,
		images []mcp.Image,
		err error,
	)
}
