package owned

import (
	"maps"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func Load(
	current *ledger.Aggregate,
	space string,
) (
	aggregate ledger.Aggregate,
	tree domaintree.Tree,
	err error,
) {
	aggregate = ledger.NewAggregate(space)
	if current != nil {
		aggregate = *current
	}
	tree, err = aggregate.Tree()
	return aggregate, tree, err
}

func Unchanged(
	current *ledger.Aggregate,
	space string,
) ledger.Aggregate {
	if current == nil {
		return ledger.NewAggregate(space)
	}
	return *current
}

func FindOwned(
	tree domaintree.Tree,
	owner folder.Owner,
	key string,
) (
	stored folder.Folder,
	found bool,
) {
	for _, candidate := range tree.Folders() {
		if candidate.Owner() == owner && candidate.OwnerKey == key {
			return candidate, true
		}
	}
	return folder.Folder{}, false
}

func WithoutIgnore(
	ignore map[string][]string,
	id string,
) (
	kept map[string][]string,
) {
	kept = maps.Clone(ignore)
	delete(kept, id)
	if len(kept) == 0 {
		return nil
	}
	return kept
}

func OwnedByID(
	tree domaintree.Tree,
	owner folder.Owner,
	id string,
) (
	stored folder.Folder,
	err error,
) {
	if owner.IsUser() {
		return folder.Folder{}, ErrUserOwner
	}
	stored, found := tree.Folder(id)
	if !found {
		return folder.Folder{}, ErrFolderMissing
	}
	if stored.Owner() != owner {
		return folder.Folder{}, ErrNotOwner
	}
	return stored, nil
}
