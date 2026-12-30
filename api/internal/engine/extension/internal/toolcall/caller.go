package toolcall

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Caller interface {
	Call(
		ctx context.Context,
		key idempotency.Key,
		provider string,
		ask Ask,
	) (
		result wittypes.ToolResult,
		err error,
	)
}
