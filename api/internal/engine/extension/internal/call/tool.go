package call

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Tool interface {
	Tool(
		ctx context.Context,
		id domain.ExtensionID,
		name string,
		args string,
		provider string,
		call contract.ContextCall,
	) (
		result runtime.ToolResult,
		err error,
	)
	Tools(
		id domain.ExtensionID,
	) []registry.ToolDefinition
	Crash(
		ctx context.Context,
		id domain.ExtensionID,
	) error
}
