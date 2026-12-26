package event

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host"

	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
)

type importedEmitter struct {
	imports Imports
}

func New(imports Imports) Emitter {
	return importedEmitter{imports: imports}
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
