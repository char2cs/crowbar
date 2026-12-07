package command

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
)

type DetachFolder struct {
	Space string
	ID    string
}

func (c DetachFolder) AggregateID() string {
	return c.Space
}

func (c DetachFolder) EventName() string {
	return "folder.detached." + c.Space
}

func (c DetachFolder) ShouldSnapshot() bool {
	return true
}

func (c DetachFolder) Validate(
	current *store.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c DetachFolder) EmitEvent(
	current *store.Aggregate,
) store.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return unchanged(current, c.Space)
	}
	return next
}

func (c DetachFolder) next(
	current *store.Aggregate,
) (
	next store.Aggregate,
	err error,
) {
	aggregate, tree, err := load(current, c.Space)
	if err != nil {
		return store.Aggregate{}, err
	}
	stored, found := tree.Folder(c.ID)
	if !found {
		return store.Aggregate{}, fmt.Errorf("folder: detach %s: %w", c.ID, ErrFolderMissing)
	}
	if stored.Owner().IsUser() {
		return store.Aggregate{}, fmt.Errorf("folder: detach %s: %w", c.ID, ErrUserOwner)
	}
	detached, err := tree.Detach(c.ID)
	if err != nil {
		return store.Aggregate{}, fmt.Errorf("folder: detach %s: %w", c.ID, err)
	}
	next = aggregate.WithTree(detached)
	next.Ignore = withoutIgnore(next.Ignore, c.ID)
	return next, nil
}
