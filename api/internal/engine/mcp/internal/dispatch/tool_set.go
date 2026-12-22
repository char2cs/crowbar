package dispatch

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/listing"
)

type ToolSet interface {
	Tools() []listing.Tool
	Call(ctx context.Context, name string, args json.RawMessage) (string, error)
}
