package structure

import (
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type ruleCatalogue interface {
	Catalogue() registry.Catalogue
}

func requireOwnerOn(
	extensions ruleCatalogue,
	owned domainfolder.Folder,
) error {
	owner := ownerOf(owned)
	for _, provision := range extensions.Catalogue().Interfaces {
		if provision.Provider == owner && provision.Available {
			return nil
		}
	}
	return RuleOwnerOff{Extension: owner}
}

func requireOwnerOnAt(
	extensions ruleCatalogue,
	tree domainfolder.Tree,
	from string,
) error {
	nearest, found := ownedAtOrAbove(tree, from)
	if !found {
		return nil
	}
	return requireOwnerOn(extensions, nearest)
}
