package ignore

import (
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Set struct {
	Space    string
	Owner    folder.Owner
	ID       string
	Patterns []string
	Paths    owned.Allowed
}

func (c Set) AggregateID() string {
	return c.Space
}

func (c Set) EventName() string {
	return "folder.ignore-set." + c.Space
}

func (c Set) ShouldSnapshot() bool {
	return true
}

func (c Set) Validate(
	current *ledger.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c Set) EmitEvent(
	current *ledger.Aggregate,
) ledger.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return owned.Unchanged(current, c.Space)
	}
	return next
}

func (c Set) next(
	current *ledger.Aggregate,
) (
	next ledger.Aggregate,
	err error,
) {
	aggregate, tree, err := owned.Load(current, c.Space)
	if err != nil {
		return ledger.Aggregate{}, err
	}
	if err = c.permitted(tree); err != nil {
		return ledger.Aggregate{}, fmt.Errorf("folder: set ignore patterns of %s: %w", c.ID, err)
	}
	next = aggregate
	next.Ignore = c.replaced(aggregate.Ignore)
	return next, nil
}

func (c Set) permitted(
	tree domaintree.Tree,
) error {
	stored, err := owned.ByID(tree, c.Owner, c.ID)
	if err != nil {
		return err
	}
	reachable := stored.Path != "" && c.Paths != nil && c.Paths.Allows(stored.Path)
	clearing := len(c.Patterns) == 0
	if !reachable && !clearing {
		return ErrIgnoreNeedsPath
	}
	return checkIgnoreLimits(c.Patterns)
}

func (c Set) replaced(
	ignore map[string][]string,
) (
	kept map[string][]string,
) {
	if len(c.Patterns) == 0 {
		return owned.WithoutIgnore(ignore, c.ID)
	}
	kept = maps.Clone(ignore)
	if kept == nil {
		kept = map[string][]string{}
	}
	kept[c.ID] = slices.Clone(c.Patterns)
	return kept
}
