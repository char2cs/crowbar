package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const exportMcpCall = "mcp-call"

func (e *Exports) McpCall(
	ctx context.Context,
	name string,
	args string,
	built model.Context,
) (
	outcome wittypes.ToolOutcome,
	err error,
) {
	entered, cancel, wired, err := e.enter(ctx, built)
	if err != nil {
		return outcome, err
	}
	defer cancel()
	return settled[wittypes.ToolOutcome](e.instance.Call(entered, exportMcpCall, name, args, wired))
}
