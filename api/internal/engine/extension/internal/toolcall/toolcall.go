package toolcall

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	replay "github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/idempotency"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

func New(
	replays replay.Store,
	waits *continuation.Table,
	limits port.ToolLimits,
) Caller {
	return &settler{replays: replays, waits: waits, limits: limits}
}
