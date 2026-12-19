package detach

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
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
	current *ledger.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c DetachAll) EmitEvent(
	current *ledger.Aggregate,
) ledger.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return owned.Unchanged(current, c.Space)
	}
	return next
}

func (c DetachAll) next(
	current *ledger.Aggregate,
) (
	next ledger.Aggregate,
	err error,
) {
	aggregate, tree, err := owned.Load(current, c.Space)
	if err != nil {
		return ledger.Aggregate{}, err
	}
	detached, err := tree.DetachOwnedBy(c.Owner)
	if err != nil {
		return ledger.Aggregate{}, fmt.Errorf("folder: detach all of %s: %w", c.Owner, err)
	}
	next = aggregate.WithTree(detached)
	for _, id := range ownedIDs(tree, c.Owner) {
		next.Ignore = owned.WithoutIgnore(next.Ignore, id)
	}
	return next, nil
}

func ownedIDs(
	tree domaintree.Tree,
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
