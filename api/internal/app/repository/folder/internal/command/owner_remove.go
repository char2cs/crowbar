package command

import (
	"fmt"
	"maps"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type OwnerRemove struct {
	Space   string
	Owner   folder.Owner
	Key     string
	Removal OwnerRemoval
	Working threadview.Working
}

func (c OwnerRemove) AggregateID() string {
	return c.Space
}

func (c OwnerRemove) EventName() string {
	return "folder.owner-removed." + c.Space
}

func (c OwnerRemove) ShouldSnapshot() bool {
	return true
}

func (c OwnerRemove) Validate(
	current *store.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c OwnerRemove) EmitEvent(
	current *store.Aggregate,
) store.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return unchanged(current, c.Space)
	}
	return next
}

func (c OwnerRemove) next(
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
		return store.Aggregate{}, c.wrap(ErrUserOwner)
	}
	stored, found := findOwned(layout, c.Owner, c.Key)
	if !found {
		return aggregate, nil
	}
	if err = c.permitted(stored); err != nil {
		return store.Aggregate{}, c.wrap(err)
	}
	return c.apply(aggregate, layout, stored)
}

func (c OwnerRemove) wrap(
	err error,
) error {
	return fmt.Errorf("folder: remove %s: %w", c.Key, err)
}

func (c OwnerRemove) permitted(
	stored folder.Folder,
) error {
	if c.Removal.LeaseHeldByOther {
		return ErrLeaseHeld
	}
	guarded := c.Removal.PathExists || stored.State.Kind != folder.StateReady
	allowed := c.Removal.Origin.IsUser() || c.Removal.InsidePrepare
	if guarded && !allowed {
		return ErrRemovalRefused
	}
	return nil
}

func (c OwnerRemove) apply(
	aggregate store.Aggregate,
	layout tree.Tree,
	stored folder.Folder,
) (
	next store.Aggregate,
	err error,
) {
	if c.leavesDetached(layout, stored) {
		return c.detach(aggregate, layout, stored)
	}
	removed, err := layout.RemoveFolder(stored.ID, c.Working)
	if err != nil {
		return store.Aggregate{}, c.wrap(err)
	}
	return aggregate.WithTree(removed), nil
}

func (c OwnerRemove) leavesDetached(
	layout tree.Tree,
	stored folder.Folder,
) bool {
	pathGone := !c.Removal.PathExists
	ready := stored.State.Kind == folder.StateReady
	return pathGone && ready && len(layout.Children(stored.ID)) > 0
}

func (c OwnerRemove) detach(
	aggregate store.Aggregate,
	layout tree.Tree,
	stored folder.Folder,
) (
	next store.Aggregate,
	err error,
) {
	detached, err := layout.Detach(stored.ID)
	if err != nil {
		return store.Aggregate{}, c.wrap(err)
	}
	next = aggregate.WithTree(detached)
	next.Ignore = withoutIgnore(next.Ignore, stored.ID)
	return next, nil
}

func withoutIgnore(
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
