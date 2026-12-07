package command

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type DetachAll struct {
	Space string
	Owner folder.Owner
}

func (c DetachAll) AggregateID() string {
	return c.Space
}

func (c DetachAll) EventName() string {
	return "folder.detached-all." + c.Space
}

func (c DetachAll) ShouldSnapshot() bool {
	return true
}

func (c DetachAll) Validate(
	current *store.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c DetachAll) EmitEvent(
	current *store.Aggregate,
) store.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return unchanged(current, c.Space)
	}
	return next
}

func (c DetachAll) next(
	current *store.Aggregate,
) (
	next store.Aggregate,
	err error,
) {
	aggregate, tree, err := load(current, c.Space)
	if err != nil {
		return store.Aggregate{}, err
	}
	detached, err := tree.DetachOwnedBy(c.Owner)
	if err != nil {
		return store.Aggregate{}, fmt.Errorf("folder: detach all of %s: %w", c.Owner, err)
	}
	next = aggregate.WithTree(detached)
	for _, id := range ownedIDs(tree, c.Owner) {
		next.Ignore = withoutIgnore(next.Ignore, id)
	}
	return next, nil
}

func ownedIDs(
	tree folder.Tree,
	owner folder.Owner,
) (
	ids []string,
) {
	for _, stored := range tree.Folders() {
		if stored.Owner() == owner {
			ids = append(ids, stored.ID)
		}
	}
	return ids
}
