package state

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func Fill(
	imports *wit.Imports,
	resolve func(context.Context) wit.Imports,
) {
	imports.Storage = ctxStorage{resolve: resolve}
	imports.Settings = ctxSettings{resolve: resolve}
	imports.Migration = ctxMigration{resolve: resolve}
}
