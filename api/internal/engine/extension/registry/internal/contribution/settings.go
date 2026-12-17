package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func setting(
	declared manifest.Setting,
) Setting {
	return Setting{
		Key:         declared.Key,
		Section:     declared.Section,
		Title:       declared.Title,
		Description: declared.Description,
		Type:        declared.Type,
		Default:     declared.Default,
		Scope:       declared.Scope,
	}
}
