package command

import (
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func load(
	current *ledger.Aggregate,
	space string,
) (
	aggregate ledger.Aggregate,
	tree folder.Tree,
	err error,
) {
	aggregate = ledger.NewAggregate(space)
	if current != nil {
		aggregate = *current
	}
	tree, err = aggregate.Tree()
	return aggregate, tree, err
}

func unchanged(
	current *ledger.Aggregate,
	space string,
) ledger.Aggregate {
	if current == nil {
		return ledger.NewAggregate(space)
	}
	return *current
}

func findOwned(
	tree folder.Tree,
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
