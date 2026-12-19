package registry

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func (r *Registry) Tools(
	id extension.ID,
) []ToolDefinition {
	return r.tools.Tools(id.String())
}

func (r *Registry) Hermes(
	order []string,
) ToolSelection {
	return r.tools.Hermes(order)
}
