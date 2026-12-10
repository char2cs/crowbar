package offer

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func command(
	declared manifest.Command,
) contribution.Command {
	return contribution.Command{
		ID:         declared.ID,
		Title:      declared.Title,
		When:       declared.When,
		Keybinding: declared.Keybinding,
		Opens:      opens(declared.Opens),
	}
}
