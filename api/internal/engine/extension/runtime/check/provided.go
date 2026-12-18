package check

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

const missingImplementation = "instantiate %s: missing implementation"

func Provided(imports wit.Imports) (err error) {
	provided := []struct {
		id  string
		set bool
	}{
		{wit.WallClockID, imports.WallClock != nil},
		{wit.RandomID, imports.Random != nil},
		{wit.CallsID, imports.Calls != nil},
		{wit.ConstraintsID, imports.Constraints != nil},
		{wit.DecorationsID, imports.Decorations != nil},
		{wit.EventsID, imports.Events != nil},
		{wit.FoldersID, imports.Folders != nil},
		{wit.FsID, imports.Fs != nil},
		{wit.InteropID, imports.Interop != nil},
		{wit.LogID, imports.Log != nil},
		{wit.MigrationID, imports.Migration != nil},
		{wit.NetID, imports.Net != nil},
		{wit.OperationsID, imports.Operations != nil},
		{wit.ProcessID, imports.Process != nil},
		{wit.SecretID, imports.Secret != nil},
		{wit.SettingsID, imports.Settings != nil},
		{wit.SpacesID, imports.Spaces != nil},
		{wit.StorageID, imports.Storage != nil},
		{wit.ThreadsID, imports.Threads != nil},
	}
	for _, entry := range provided {
		if !entry.set {
			return fmt.Errorf(missingImplementation, entry.id)
		}
	}
	return nil
}
