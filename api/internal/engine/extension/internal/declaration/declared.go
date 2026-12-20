package declaration

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Declared struct {
	Registry *registry.Registry
}

func (d Declared) Schema(
	owner extension.ID,
	name string,
) (
	schema json.RawMessage,
	declared bool,
) {
	return d.Registry.EventSchema(owner, name)
}

func (d Declared) Owns(
	owner extension.ID,
	panel string,
) bool {
	return d.Registry.OwnsPanel(owner, panel)
}
