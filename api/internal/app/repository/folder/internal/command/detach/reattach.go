package detach

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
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
	current *ledger.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c DetachReattach) EmitEvent(
	current *ledger.Aggregate,
) ledger.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return owned.Unchanged(current, c.Space)
	}
	return next
}

func (c DetachReattach) next(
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
		return ledger.Aggregate{}, fmt.Errorf("folder: reattach %s: %w", c.Key, owned.ErrUserOwner)
	}
	stored, found := owned.FindOwned(tree, c.Owner, c.Key)
	if !found {
		return ledger.Aggregate{}, fmt.Errorf("folder: reattach %s: %w", c.Key, owned.ErrFolderMissing)
	}
	if !stored.Detached {
		return aggregate, nil
	}
	drawn, err := tree.Update(stored.ID, domaintree.Update{
		Rev:       stored.Rev,
		Parent:    stored.Parent,
		Path:      stored.Path,
		Style:     stored.Style,
		State:     stored.State,
		ForThread: stored.ForThread(),
	})
	if err != nil {
		return ledger.Aggregate{}, fmt.Errorf("folder: reattach %s: %w", c.Key, err)
	}
	return aggregate.WithTree(drawn), nil
}
