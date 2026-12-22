package rule

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/refusal"
	"github.com/char2cs/crowbar/api/internal/domain/extension"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Owners interface {
	On(id extension.ID) bool
}

func RequireOwnerOn(
	extensions Owners,
	owned domainfolder.Folder,
) error {
	owner := OwnerOf(owned)
	if extensions.On(owner) {
		return nil
	}
	return refusal.RuleOwnerOff{Extension: owner}
}

func RequireOwnerOnAt(
	extensions Owners,
	layout tree.Tree,
	from string,
) error {
	nearest, found := OwnedAtOrAbove(layout, from)
	if !found {
		return nil
	}
	return RequireOwnerOn(extensions, nearest)
}

func OwnerOf(
	stored domainfolder.Folder,
) extension.ID {
	return extension.ID(stored.Owner().String())
}
