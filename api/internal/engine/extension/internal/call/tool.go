package call

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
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
