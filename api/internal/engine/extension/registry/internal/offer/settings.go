package offer

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func setting(
	declared manifest.Setting,
) contribution.Setting {
	return contribution.Setting{
		Key:         declared.Key,
		Section:     declared.Section,
		Title:       declared.Title,
		Description: declared.Description,
		Type:        declared.Type,
		Default:     declared.Default,
		Scope:       declared.Scope,
	}
}
