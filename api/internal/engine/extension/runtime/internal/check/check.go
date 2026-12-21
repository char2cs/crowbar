package check

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/wasi"
	witcalls "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/calls"
	witconstraints "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/constraints"
	witdecorations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/decorations"
	witevents "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/events"
	witfolders "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/folders"
	witfs "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/fs"
	witinterop "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/interop"
	witlog "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/log"
	witmigration "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/migration"
	witnet "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/net"
	witoperations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/operations"
	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"
	witrandom "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/random"
	witsecret "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/secret"
	witsettings "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/settings"
	witspaces "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/spaces"
	witstorage "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/storage"
	witthreads "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/threads"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	witwallclock "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/wallclock"

	"github.com/partite-ai/wacogo"
	"github.com/partite-ai/wacogo/wasmparser"
)

func Imports(imports []wacogo.ImportDesc) (err error) {
	for _, imported := range imports {
		if !importAllowed(imported.Name) {
			return &ImportError{Name: imported.Name}
		}
	}
	return nil
}

func importAllowed(name string) (allowed bool) {
	canonical := wasmparser.CanonicalizeImportName(name)
	return slices.ContainsFunc(
		append(worldImports(), wasi.Allowed()...),
		func(known string) bool { return wasmparser.CanonicalizeImportName(known) == canonical },
	)
}

func worldImports() (names []string) {
	return []string{
		witwallclock.ID,
		witrandom.ID,
		wittypes.ID,
		witcalls.ID,
		witconstraints.ID,
		witdecorations.ID,
		witevents.ID,
		witfolders.ID,
		witfs.ID,
		witinterop.ID,
		witlog.ID,
		witmigration.ID,
		witnet.ID,
		witoperations.ID,
		witprocess.ID,
		witsecret.ID,
		witsettings.ID,
		witspaces.ID,
		witstorage.ID,
		witthreads.ID,
	}
}
