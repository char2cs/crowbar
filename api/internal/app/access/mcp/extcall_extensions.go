package mcp

import (
	"context"
	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	extshape "github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type ExtcallExtensions interface {
	Tool(
		ctx context.Context,
		id extension.ID,
		name string,
		args string,
		provider string,
		call extshape.CallContext,
	) (
		runtime.ToolResult,
		error,
	)
}
