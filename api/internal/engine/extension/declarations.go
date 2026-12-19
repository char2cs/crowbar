package extension

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type declarations struct {
	registry *registry.Registry
}

func (d declarations) Schema(
	owner extension.ID,
	name string,
) (
	schema json.RawMessage,
	declared bool,
) {
	return d.registry.EventSchema(owner, name)
}

func (d declarations) Owns(
	owner extension.ID,
	panel string,
) bool {
	return d.registry.OwnsPanel(owner, panel)
}
