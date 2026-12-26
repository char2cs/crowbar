package signal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func Fill(
	imports *wit.Imports,
	resolve func(context.Context) wit.Imports,
) {
	imports.Events = ctxEvents{resolve: resolve}
	imports.Decorations = ctxDecorations{resolve: resolve}
	imports.Constraints = ctxConstraints{resolve: resolve}
	imports.Calls = ctxCalls{resolve: resolve}
	imports.Interop = ctxInterop{resolve: resolve}
}
