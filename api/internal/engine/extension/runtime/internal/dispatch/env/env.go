package env

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func Fill(
	imports *wit.Imports,
	resolve func(context.Context) wit.Imports,
) {
	imports.WallClock = ctxWallClock{resolve: resolve}
	imports.Random = ctxRandom{resolve: resolve}
	imports.Log = ctxLog{resolve: resolve}
}
