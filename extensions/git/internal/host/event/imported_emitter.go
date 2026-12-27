package event

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/errand"
	"github.com/char2cs/crowbar/extensions/git/internal/host"

	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
)

type importedEmitter struct {
	imports Imports
}

func New(imports Imports) Emitter {
	return importedEmitter{imports: imports}
}

func NewSpreader(imports Imports) errand.Spreader {
	return importedEmitter{imports: imports}
}

func (e importedEmitter) Spread(
	name string,
	space string,
	folders []string,
) error {
	if len(folders) == 0 {
		return nil
	}
	result := e.imports.Spread(name, space, cm.ToList(keysOf(folders)))
	if problem := result.Err(); problem != nil {
		return host.Error(e.imports.Release, *problem)
	}
	return nil
}

func keysOf(folders []string) (keys []witevents.FolderKey) {
	keys = make([]witevents.FolderKey, 0, len(folders))
	for _, folder := range folders {
		keys = append(keys, witevents.FolderKey(folder))
	}
	return keys
}

func (e importedEmitter) Emit(
	name string,
	payload string,
) error {
	result := e.imports.Emit(name, witevents.JSON(payload))
	if problem := result.Err(); problem != nil {
		return host.Error(e.imports.Release, *problem)
	}
	return nil
}
