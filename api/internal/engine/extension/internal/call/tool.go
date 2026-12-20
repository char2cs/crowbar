package call

import (
	"context"
	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Tool interface {
	Tool(
		ctx context.Context,
		id extension.ID,
		name string,
		args string,
		provider string,
		call contract.ContextCall,
	) (
		result runtime.ToolResult,
		err error,
	)
	Tools(
		id extension.ID,
	) []registry.ToolDefinition
	Crash(
		ctx context.Context,
		id extension.ID,
	) error
}
