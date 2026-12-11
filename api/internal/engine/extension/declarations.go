package extension

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type declarations struct {
	registry *registry.Registry
}

func (d declarations) Schema(
	owner domain.ExtensionID,
	name string,
) (
	schema json.RawMessage,
	declared bool,
) {
	return d.registry.EventSchema(owner, name)
}

func (d declarations) Owns(
	owner domain.ExtensionID,
	panel string,
) bool {
	return d.registry.OwnsPanel(owner, panel)
}
