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

// Seen is the folder as its owner sees it: user folders above it are skipped,
// since an owner cannot name them and would read their child as unparented.
func Seen(
	tree domaintree.Tree,
	stored folder.Folder,
) folder.Folder {
	for {
		above, found := tree.Folder(stored.Parent)
		if !found || !above.Owner().IsUser() {
			return stored
		}
		stored.Parent = above.Parent
	}
}
