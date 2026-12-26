package scope

import (
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func Within(
	layout domaintree.Tree,
	held domainfolder.Folder,
	root string,
) bool {
	if root == "" {
		return true
	}
	for steps := len(layout.Folders()); steps >= 0; steps-- {
		if held.ID == root {
			return true
		}
		parent, found := layout.Folder(held.Parent)
		if !found {
			return false
		}
		held = parent
	}
	return false
}
