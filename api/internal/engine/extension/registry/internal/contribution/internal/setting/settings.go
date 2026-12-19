package setting

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func From(
	declared manifest.Setting,
) Declaration {
	return Declaration{
		Key:         declared.Key,
		Section:     declared.Section,
		Title:       declared.Title,
		Description: declared.Description,
		Type:        declared.Type,
		Default:     declared.Default,
		Scope:       declared.Scope,
	}
}
