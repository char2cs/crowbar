package wacogo

import (
	"slices"
	"strings"

	"github.com/partite-ai/wacogo"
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
	if slices.Contains(worldImports(), name) {
		return true
	}
	unversioned, _, _ := strings.Cut(name, versionSeparator)
	return slices.Contains(AllowedWASIImports(), unversioned)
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
