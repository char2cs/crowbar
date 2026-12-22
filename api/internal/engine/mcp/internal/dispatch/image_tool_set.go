package dispatch

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/image"
)

type imageToolSet interface {
	ToolSet
	CallWithImages(ctx context.Context, name string, args json.RawMessage) (string, []image.Image, error)
}
