package wacogo

import "fmt"

const missingImplementation = "instantiate %s: missing implementation"

func requireImports(imports Imports) (err error) {
	provided := []struct {
		id  string
		set bool
	}{
		{WallClockID, imports.WallClock != nil},
		{RandomID, imports.Random != nil},
		{CallsID, imports.Calls != nil},
		{ConstraintsID, imports.Constraints != nil},
		{DecorationsID, imports.Decorations != nil},
		{EventsID, imports.Events != nil},
		{FoldersID, imports.Folders != nil},
		{FsID, imports.Fs != nil},
		{InteropID, imports.Interop != nil},
		{LogID, imports.Log != nil},
		{MigrationID, imports.Migration != nil},
		{NetID, imports.Net != nil},
		{OperationsID, imports.Operations != nil},
		{ProcessID, imports.Process != nil},
		{SecretID, imports.Secret != nil},
		{SettingsID, imports.Settings != nil},
		{SpacesID, imports.Spaces != nil},
		{StorageID, imports.Storage != nil},
		{ThreadsID, imports.Threads != nil},
	}
	for _, entry := range provided {
		if !entry.set {
			return fmt.Errorf(missingImplementation, entry.id)
		}
	}
	return nil
}
