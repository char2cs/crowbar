package command

import (
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func load(
	current *store.Aggregate,
	space string,
) (
	aggregate store.Aggregate,
	layout tree.Tree,
	err error,
) {
	aggregate = store.NewAggregate(space)
	if current != nil {
		aggregate = *current
	}
	layout, err = aggregate.Tree()
	return aggregate, layout, err
}

func unchanged(
	current *store.Aggregate,
	space string,
) store.Aggregate {
	if current == nil {
		return store.NewAggregate(space)
	}
	return *current
}

func findOwned(
	layout tree.Tree,
	owner folder.Owner,
	key string,
) (
	stored folder.Folder,
	found bool,
) {
	for _, candidate := range layout.Folders() {
		if candidate.Owner() == owner && candidate.OwnerKey == key {
			return candidate, true
		}
	}
	return folder.Folder{}, false
}
