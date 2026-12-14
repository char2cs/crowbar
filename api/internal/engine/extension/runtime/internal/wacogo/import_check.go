package wacogo

import (
	"slices"

	"github.com/partite-ai/wacogo"
	"github.com/partite-ai/wacogo/wasmparser"
)

func checkImports(imports []wacogo.ImportDesc) (err error) {
	for _, imported := range imports {
		if !importAllowed(imported.Name) {
			return &ImportCheckError{Name: imported.Name}
		}
	}
	return nil
}

func importAllowed(name string) (allowed bool) {
	canonical := wasmparser.CanonicalizeImportName(name)
	return slices.ContainsFunc(
		append(worldImports(), versionedWASIImports()...),
		func(known string) bool { return wasmparser.CanonicalizeImportName(known) == canonical },
	)
}

func worldImports() (names []string) {
	return []string{
		WallClockID,
		RandomID,
		TypesID,
		CallsID,
		ConstraintsID,
		DecorationsID,
		EventsID,
		FoldersID,
		FsID,
		InteropID,
		LogID,
		MigrationID,
		NetID,
		OperationsID,
		ProcessID,
		SecretID,
		SettingsID,
		SpacesID,
		StorageID,
		ThreadsID,
	}
}
