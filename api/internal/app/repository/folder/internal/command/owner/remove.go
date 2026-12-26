package owner

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Remove struct {
	Space   string
	Owner   folder.Owner
	Key     string
	Removal Removal
	Working threadview.Working
}

func (c Remove) AggregateID() string {
	return c.Space
}

func (c Remove) EventName() string {
	return "folder.owner-removed." + c.Space
}

func (c Remove) ShouldSnapshot() bool {
	return true
}

func (c Remove) Validate(
	current *ledger.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c Remove) EmitEvent(
	current *ledger.Aggregate,
) ledger.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return owned.Unchanged(current, c.Space)
	}
	return next
}

func (c Remove) next(
	current *ledger.Aggregate,
) (
	next ledger.Aggregate,
	err error,
) {
	aggregate, tree, err := owned.Load(current, c.Space)
	if err != nil {
		return ledger.Aggregate{}, err
	}
	if c.Owner.IsUser() {
		return ledger.Aggregate{}, c.wrap(owned.ErrUserOwner)
	}
	stored, found := owned.FindOwned(tree, c.Owner, c.Key)
	if !found {
		return aggregate, nil
	}
	if err = c.permitted(stored); err != nil {
		return ledger.Aggregate{}, c.wrap(err)
	}
	return c.apply(aggregate, tree, stored)
}

func (c Remove) wrap(
	err error,
) error {
	return fmt.Errorf("folder: remove %s: %w", c.Key, err)
}

func (c Remove) permitted(
	stored folder.Folder,
) error {
	if c.Removal.LeaseHeldByOther {
		return owned.ErrLeaseHeld
	}
	guarded := c.Removal.PathExists || stored.State.Kind != folder.StateReady
	allowed := c.Removal.Origin.IsUser() || c.Removal.InsidePrepare
	if guarded && !allowed {
		return owned.ErrRemovalRefused
	}
	return nil
}

func (c Remove) apply(
	aggregate ledger.Aggregate,
	tree domaintree.Tree,
	stored folder.Folder,
) (
	next ledger.Aggregate,
	err error,
) {
	if c.leavesDetached(tree, stored) {
		return c.detach(aggregate, tree, stored)
	}
	removed, err := tree.RemoveFolder(stored.ID, c.Working)
	if err != nil {
		return ledger.Aggregate{}, c.wrap(err)
	}
	return aggregate.WithTree(removed), nil
}

func (c Remove) leavesDetached(
	tree domaintree.Tree,
	stored folder.Folder,
) bool {
	pathGone := !c.Removal.PathExists
	ready := stored.State.Kind == folder.StateReady
	return pathGone && ready && len(tree.Children(stored.ID)) > 0
}

func (c Remove) detach(
	aggregate ledger.Aggregate,
	tree domaintree.Tree,
	stored folder.Folder,
) (
	next ledger.Aggregate,
	err error,
) {
	detached, err := tree.Detach(stored.ID)
	if err != nil {
		return ledger.Aggregate{}, c.wrap(err)
	}
	next = aggregate.WithTree(detached)
	next.Ignore = owned.WithoutIgnore(next.Ignore, stored.ID)
	return next, nil
}
