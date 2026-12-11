package reconcile

import (
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func busyUnderOthers(
	tree domainfolder.Tree,
	op domainoperation.Operation,
) (
	busy []domainfolder.Folder,
) {
	for _, held := range tree.Folders() {
		if held.Owner().IsUser() || !within(tree, held, op.Folder) {
			continue
		}
		if held.State.Kind == domainfolder.StateBusy && held.State.Operation != op.ID {
			busy = append(busy, held)
		}
	}
	return busy
}

func within(
	tree domainfolder.Tree,
	held domainfolder.Folder,
	root string,
) bool {
	if root == "" {
		return true
	}
	for steps := len(tree.Folders()); steps >= 0; steps-- {
		if held.ID == root {
			return true
		}
		parent, found := tree.Folder(held.Parent)
		if !found {
			return false
		}
		held = parent
	}
	return false
}
