package event

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/failure"

	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
)

type Emitter struct {
	imports Imports
}

func New(imports Imports) Emitter {
	return Emitter{imports: imports}
}

func (e Emitter) Emit(
	name string,
	payload string,
) error {
	result := e.imports.Emit(name, witevents.JSON(payload))
	if problem := result.Err(); problem != nil {
		return failure.Decode(*problem)
	}
	return nil
}
