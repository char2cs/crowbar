package mcp

import (
	"context"
	"encoding/json"
)

type ImageToolSet interface {
	ToolSet
	CallWithImages(ctx context.Context, name string, args json.RawMessage) (string, []Image, error)
}
