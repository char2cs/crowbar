package check

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/wasi"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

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
		wit.WallClockID,
		wit.RandomID,
		wit.TypesID,
		wit.CallsID,
		wit.ConstraintsID,
		wit.DecorationsID,
		wit.EventsID,
		wit.FoldersID,
		wit.FsID,
		wit.InteropID,
		wit.LogID,
		wit.MigrationID,
		wit.NetID,
		wit.OperationsID,
		wit.ProcessID,
		wit.SecretID,
		wit.SettingsID,
		wit.SpacesID,
		wit.StorageID,
		wit.ThreadsID,
	}
}
