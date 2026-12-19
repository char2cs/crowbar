package detach

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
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
	current *ledger.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c DetachFolder) EmitEvent(
	current *ledger.Aggregate,
) ledger.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return owned.Unchanged(current, c.Space)
	}
	return next
}

func (c DetachFolder) next(
	current *ledger.Aggregate,
) (
	next ledger.Aggregate,
	err error,
) {
	aggregate, tree, err := owned.Load(current, c.Space)
	if err != nil {
		return ledger.Aggregate{}, err
	}
	stored, found := tree.Folder(c.ID)
	if !found {
		return ledger.Aggregate{}, fmt.Errorf("folder: detach %s: %w", c.ID, owned.ErrFolderMissing)
	}
	if stored.Owner().IsUser() {
		return ledger.Aggregate{}, fmt.Errorf("folder: detach %s: %w", c.ID, owned.ErrUserOwner)
	}
	detached, err := tree.Detach(c.ID)
	if err != nil {
		return ledger.Aggregate{}, fmt.Errorf("folder: detach %s: %w", c.ID, err)
	}
	next = aggregate.WithTree(detached)
	next.Ignore = owned.WithoutIgnore(next.Ignore, c.ID)
	return next, nil
}
