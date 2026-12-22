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

func New(
	source Source,
) Declared {
	held := registryDeclared{source: source}
	return Declared{Schemas: held, Panels: held}
}
