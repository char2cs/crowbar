package system

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func Fill(
	imports *wit.Imports,
	resolve func(context.Context) wit.Imports,
) {
	imports.Fs = ctxFs{resolve: resolve}
	imports.Process = ctxProcess{resolve: resolve}
	imports.Net = ctxNet{resolve: resolve}
	imports.Secret = ctxSecret{resolve: resolve}
}
