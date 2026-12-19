package command

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type DetachReattach struct {
	Space string
	Owner folder.Owner
	Key   string
}

func (c DetachReattach) AggregateID() string {
	return c.Space
}

func (c DetachReattach) EventName() string {
	return "folder.reattached." + c.Space
}

func (c DetachReattach) ShouldSnapshot() bool {
	return true
}

func (c DetachReattach) Validate(
	current *store.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c DetachReattach) EmitEvent(
	current *store.Aggregate,
) store.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return unchanged(current, c.Space)
	}
	return next
}

func (c DetachReattach) next(
	current *store.Aggregate,
) (
	next store.Aggregate,
	err error,
) {
	aggregate, layout, err := load(current, c.Space)
	if err != nil {
		return store.Aggregate{}, err
	}
	if c.Owner.IsUser() {
		return store.Aggregate{}, fmt.Errorf("folder: reattach %s: %w", c.Key, ErrUserOwner)
	}
	stored, found := findOwned(layout, c.Owner, c.Key)
	if !found {
		return store.Aggregate{}, fmt.Errorf("folder: reattach %s: %w", c.Key, ErrFolderMissing)
	}
	if !stored.Detached {
		return aggregate, nil
	}
	drawn, err := layout.Update(stored.ID, tree.Update{
		Rev:       stored.Rev,
		Parent:    stored.Parent,
		Path:      stored.Path,
		Style:     stored.Style,
		State:     stored.State,
		ForThread: stored.ForThread(),
	})
	if err != nil {
		return store.Aggregate{}, fmt.Errorf("folder: reattach %s: %w", c.Key, err)
	}
	return aggregate.WithTree(drawn), nil
}
