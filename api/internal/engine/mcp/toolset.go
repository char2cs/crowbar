package mcp

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/mcp/internal/protocol"
)

type Tool = protocol.Tool

type Image = protocol.Image

type Request struct {
	Server       string
	Version      string
	Instructions string
	Body         []byte
}

type ToolSet interface {
	Tools() []Tool
	Call(ctx context.Context, name string, args json.RawMessage) (string, error)
}

type ImageToolSet interface {
	ToolSet
	CallWithImages(ctx context.Context, name string, args json.RawMessage) (string, []Image, error)
}
