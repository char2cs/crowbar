package check

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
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
	witwallclock "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/wallclock"
)

const missingImplementation = "instantiate %s: missing implementation"

func Provided(imports wit.Imports) (err error) {
	provided := []struct {
		id  string
		set bool
	}{
		{witwallclock.ID, imports.WallClock != nil},
		{witrandom.ID, imports.Random != nil},
		{witcalls.ID, imports.Calls != nil},
		{witconstraints.ID, imports.Constraints != nil},
		{witdecorations.ID, imports.Decorations != nil},
		{witevents.ID, imports.Events != nil},
		{witfolders.ID, imports.Folders != nil},
		{witfs.ID, imports.Fs != nil},
		{witinterop.ID, imports.Interop != nil},
		{witlog.ID, imports.Log != nil},
		{witmigration.ID, imports.Migration != nil},
		{witnet.ID, imports.Net != nil},
		{witoperations.ID, imports.Operations != nil},
		{witprocess.ID, imports.Process != nil},
		{witsecret.ID, imports.Secret != nil},
		{witsettings.ID, imports.Settings != nil},
		{witspaces.ID, imports.Spaces != nil},
		{witstorage.ID, imports.Storage != nil},
		{witthreads.ID, imports.Threads != nil},
	}
	for _, entry := range provided {
		if !entry.set {
			return fmt.Errorf(missingImplementation, entry.id)
		}
	}
	return nil
}
