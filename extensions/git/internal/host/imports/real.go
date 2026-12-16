package imports

//go:generate make -C ../../.. bindings

import "github.com/char2cs/crowbar/extensions/git/internal/app"

func Real() app.Imports {
	return app.Imports{
		Call:       callImports(),
		Clock:      clockImports(),
		Constraint: constraintImports(),
		Decoration: decorationImports(),
		Event:      eventImports(),
		Folder:     folderImports(),
		Fs:         fsImports(),
		Log:        logImports(),
		Migration:  migrationImports(),
		Net:        netImports(),
		Operation:  operationImports(),
		Process:    processImports(),
		Random:     randomImports(),
		Setting:    settingImports(),
		Space:      spaceImports(),
		Storage:    storageImports(),
		Thread:     threadImports(),
	}
}
