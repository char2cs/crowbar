package alloc

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/core/paths"
)

type Path struct {
	Home      string
	Space     string
	Extension string
	Hint      string
	Key       string
}

func (c Path) AggregateID() string {
	return c.Space
}

func (c Path) EventName() string {
	return "folder.allocated." + c.Space
}

func (c Path) ShouldSnapshot() bool {
	return true
}

func (c Path) CommandID() string {
	if c.Key == "" {
		return ""
	}
	return fmt.Sprintf("folder.allocate/%s/%s/%s", c.Space, c.Extension, c.Key)
}

func (c Path) Validate(
	current *ledger.Aggregate,
) error {
	_, err := c.Path(current)
	return err
}

func (c Path) EmitEvent(
	current *ledger.Aggregate,
) ledger.Aggregate {
	next := owned.Unchanged(current, c.Space)
	path, err := c.Path(current)
	if err != nil {
		return next
	}
	next.Allocations = append(slices.Clone(next.Allocations), record.AllocationRecord{
		Space:     c.Space,
		Path:      path,
		Extension: c.Extension,
	})
	return next
}

func (c Path) Path(
	current *ledger.Aggregate,
) (
	path string,
	err error,
) {
	if c.Space == "" || c.Extension == "" {
		return "", fmt.Errorf("folder: allocate %q: %w", c.Hint, ErrAllocationScope)
	}
	base, err := hintBase(paths.SpaceExtensionDir(c.Home, c.Space, c.Extension), c.Hint)
	if err != nil {
		return "", fmt.Errorf("folder: allocate %q: %w", c.Hint, err)
	}
	generation := nextGeneration(owned.Unchanged(current, c.Space), base)
	return base + generationSeparator + strconv.FormatUint(generation, 10), nil
}
