package mcp

import (
	"context"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type ExtcallExtensions interface {
	Tool(
		ctx context.Context,
		id domainextension.ID,
		name string,
		args string,
		provider string,
		call extension.CallContext,
	) (
		runtime.ToolResult,
		error,
	)
}
