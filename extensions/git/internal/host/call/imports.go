package call

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	witcalls "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/calls"
)

type Imports struct {
	Release handover.Release
	Pending func(
		timeoutMs uint64,
		onTimeout witcalls.ToolResult,
		topic string,
	) string
	Complete func(
		waitID string,
		value witcalls.ToolResult,
	) cm.Result[witcalls.Error, struct{}, witcalls.Error]
	List func(topic string) cm.List[string]
}
