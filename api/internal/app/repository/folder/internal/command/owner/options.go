package owner

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/option"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
)

type SetOptions struct {
	Space   string
	Owner   folder.Owner
	Key     string
	Options option.Options
}

func (c SetOptions) AggregateID() string {
	return c.Space
}

func (c SetOptions) EventName() string {
	return "folder.options-set." + c.Space
}

func (c SetOptions) ShouldSnapshot() bool {
	return true
}

func (c SetOptions) Validate(
	current *ledger.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c SetOptions) EmitEvent(
	current *ledger.Aggregate,
) ledger.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return owned.Unchanged(current, c.Space)
	}
	return next
}

func (c SetOptions) next(
	current *ledger.Aggregate,
) (
	next ledger.Aggregate,
	err error,
) {
	aggregate, tree, err := owned.Load(current, c.Space)
	if err != nil {
		return ledger.Aggregate{}, err
	}
	stored, found := owned.FindOwned(tree, c.Owner, c.Key)
	if !found {
		return ledger.Aggregate{}, row.Missing("set options of " + c.Key)
	}
	set, err := tree.SetOptions(stored.ID, c.Options)
	if err != nil {
		return ledger.Aggregate{}, fmt.Errorf("folder: set options of %s: %w", c.Key, err)
	}
	return aggregate.WithTree(set), nil
}
