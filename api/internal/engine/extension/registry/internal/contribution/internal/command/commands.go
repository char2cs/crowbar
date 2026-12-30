package command

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func From(
	declared manifest.Command,
) Declaration {
	return Declaration{
		ID:         declared.ID,
		Title:      declared.Title,
		Icon:       declared.Icon,
		When:       declared.When,
		Keybinding: declared.Keybinding,
		Opens:      open.From(declared.Opens),
	}
}
