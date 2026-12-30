package toolcall

import (
	"context"

	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Ask func(
	ctx context.Context,
) (
	outcome wittypes.ToolOutcome,
	err error,
)
