package declaration

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type registryDeclared struct {
	source Source
}

func (d registryDeclared) Schema(
	owner extension.ID,
	name string,
) (
	schema json.RawMessage,
	declared bool,
) {
	return d.source.EventSchema(owner, name)
}

func (d registryDeclared) Owns(
	owner extension.ID,
	panel string,
) bool {
	return d.source.OwnsPanel(owner, panel)
}

func (d registryDeclared) Draws(
	owner extension.ID,
	surface string,
) bool {
	return d.source.Draws(owner, surface)
}

func (d registryDeclared) Names(
	owner extension.ID,
	name string,
) bool {
	return d.source.Names(owner, name)
}

func (d registryDeclared) Constrains(
	owner extension.ID,
	op string,
) bool {
	return d.source.Constrains(owner, op)
}

func (d registryDeclared) Takes(
	owner extension.ID,
	event string,
) bool {
	return d.source.Takes(owner, event)
}

func New(
	source Source,
) Declared {
	return registryDeclared{source: source}
}
