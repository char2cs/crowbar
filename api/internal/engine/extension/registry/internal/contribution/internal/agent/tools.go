package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func From(
	declared manifest.Tool,
) Tool {
	return Tool{
		Name:        declared.Name,
		Description: declared.Description,
		Schema:      declared.Schema,
		ReadOnly:    declared.ReadOnly,
	}
}
