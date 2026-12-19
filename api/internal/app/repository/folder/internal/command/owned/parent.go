package owned

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func KeptPlacement(
	tree domaintree.Tree,
	stored folder.Folder,
	wanted string,
) string {
	at := stored.Parent
	for at != wanted {
		between, found := tree.Folder(at)
		if !found || !between.Owner().IsUser() {
			return wanted
		}
		at = between.Parent
	}
	return stored.Parent
}
