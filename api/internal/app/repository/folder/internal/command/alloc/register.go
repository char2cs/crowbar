package alloc

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	storerecord "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
)

type Register struct {
	Space     string
	Extension string
	Path      string
}

func (c Register) AggregateID() string {
	return c.Space
}

func (c Register) EventName() string {
	return "folder.allocation-registered." + c.Space
}

func (c Register) ShouldSnapshot() bool {
	return true
}

func (c Register) Validate(
	current *ledger.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c Register) EmitEvent(
	current *ledger.Aggregate,
) ledger.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return owned.Unchanged(current, c.Space)
	}
	return next
}

func (c Register) next(
	current *ledger.Aggregate,
) (
	next ledger.Aggregate,
	err error,
) {
	aggregate := owned.Unchanged(current, c.Space)
	named := c.Space != "" && c.Extension != ""
	if !named || !filepath.IsAbs(c.Path) {
		return ledger.Aggregate{}, fmt.Errorf("folder: register %q: %w", c.Path, ErrAllocationScope)
	}
	path := filepath.Clean(c.Path)
	if Held(&aggregate, c.Extension, path) {
		return aggregate, nil
	}
	if allocatedToAnyone(aggregate, path) {
		return ledger.Aggregate{}, fmt.Errorf("folder: register %q: %w", path, ErrAllocatedElsewhere)
	}
	aggregate.Allocations = append(slices.Clone(aggregate.Allocations), storerecord.AllocationRecord{
		Space:     c.Space,
		Path:      path,
		Extension: c.Extension,
	})
	return aggregate, nil
}

func allocatedToAnyone(
	aggregate ledger.Aggregate,
	path string,
) bool {
	return slices.ContainsFunc(aggregate.Allocations, func(record storerecord.AllocationRecord) bool {
		return record.Path == path
	})
}
