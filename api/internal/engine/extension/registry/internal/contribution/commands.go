package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func command(
	declared manifest.Command,
) Command {
	return Command{
		ID:         declared.ID,
		Title:      declared.Title,
		When:       declared.When,
		Keybinding: declared.Keybinding,
		Opens:      opens(declared.Opens),
	}
}
