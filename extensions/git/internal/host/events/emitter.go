package event

import witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"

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
	if failure := result.Err(); failure != nil {
		return decodeError(*failure)
	}
	return nil
}
