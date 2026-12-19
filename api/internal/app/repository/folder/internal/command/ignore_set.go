package command

import (
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type IgnoreSet struct {
	Space    string
	Owner    folder.Owner
	ID       string
	Patterns []string
	Paths    OwnerAllowed
}

func (c IgnoreSet) AggregateID() string {
	return c.Space
}

func (c IgnoreSet) EventName() string {
	return "folder.ignore-set." + c.Space
}

func (c IgnoreSet) ShouldSnapshot() bool {
	return true
}

func (c IgnoreSet) Validate(
	current *store.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c IgnoreSet) EmitEvent(
	current *store.Aggregate,
) store.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return unchanged(current, c.Space)
	}
	return next
}

func (c IgnoreSet) next(
	current *store.Aggregate,
) (
	next store.Aggregate,
	err error,
) {
	aggregate, layout, err := load(current, c.Space)
	if err != nil {
		return store.Aggregate{}, err
	}
	if err = c.permitted(layout); err != nil {
		return store.Aggregate{}, fmt.Errorf("folder: set ignore patterns of %s: %w", c.ID, err)
	}
	next = aggregate
	next.Ignore = c.replaced(aggregate.Ignore)
	return next, nil
}

func (c IgnoreSet) permitted(
	layout tree.Tree,
) error {
	stored, err := ownedByID(layout, c.Owner, c.ID)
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

func (c IgnoreSet) replaced(
	ignore map[string][]string,
) (
	kept map[string][]string,
) {
	if len(c.Patterns) == 0 {
		return withoutIgnore(ignore, c.ID)
	}
	kept = maps.Clone(ignore)
	if kept == nil {
		kept = map[string][]string{}
	}
	kept[c.ID] = slices.Clone(c.Patterns)
	return kept
}
