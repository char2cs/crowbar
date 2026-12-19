package command

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"

	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func keptPlacement(
	layout tree.Tree,
	stored folder.Folder,
	wanted string,
) string {
	at := stored.Parent
	for at != wanted {
		between, found := layout.Folder(at)
		if !found || !between.Owner().IsUser() {
			return wanted
		}
		at = between.Parent
	}
	return stored.Parent
}
