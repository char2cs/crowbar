package structure

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type ruleOwners interface {
	On(id extension.ID) bool
}

func requireOwnerOn(
	extensions ruleOwners,
	owned domainfolder.Folder,
) error {
	owner := ownerOf(owned)
	if extensions.On(owner) {
		return nil
	}
	return RuleOwnerOff{Extension: owner}
}

func requireOwnerOnAt(
	extensions ruleOwners,
	tree tree.Tree,
	from string,
) error {
	nearest, found := ownedAtOrAbove(tree, from)
	if !found {
		return nil
	}
	return requireOwnerOn(extensions, nearest)
}
