package structure

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type ruleOwners interface {
	On(id domain.ExtensionID) bool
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
	tree domainfolder.Tree,
	from string,
) error {
	nearest, found := ownedAtOrAbove(tree, from)
	if !found {
		return nil
	}
	return requireOwnerOn(extensions, nearest)
}
