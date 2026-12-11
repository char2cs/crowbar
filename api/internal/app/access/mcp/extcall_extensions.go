package mcp

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type ExtcallExtensions interface {
	Tool(
		ctx context.Context,
		id domain.ExtensionID,
		name string,
		args string,
		provider string,
		call extension.CallContext,
	) (
		runtime.ToolResult,
		error,
	)
}
