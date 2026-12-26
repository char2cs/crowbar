package workspace

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func Fill(
	imports *wit.Imports,
	resolve func(context.Context) wit.Imports,
) {
	imports.Folders = ctxFolders{resolve: resolve}
	imports.Spaces = ctxSpaces{resolve: resolve}
	imports.Threads = ctxThreads{resolve: resolve}
	imports.Operations = ctxOperations{resolve: resolve}
}
