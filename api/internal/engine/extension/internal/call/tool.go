package call

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Tool interface {
	Tool(
		ctx context.Context,
		id extension.ID,
		name string,
		args string,
		provider string,
		call scope.ContextCall,
	) (
		result wittypes.ToolResult,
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
