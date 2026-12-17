package mcp

import (
	"context"
	"encoding/json"
)

type ToolSet interface {
	Tools() []Tool
	Call(ctx context.Context, name string, args json.RawMessage) (string, error)
}
