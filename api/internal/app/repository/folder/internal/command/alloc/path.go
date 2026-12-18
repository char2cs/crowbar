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

type AllocPath struct {
	Home      string
	Space     string
	Extension string
	Hint      string
	Key       string
}

func (c AllocPath) AggregateID() string {
	return c.Space
}

func (c AllocPath) EventName() string {
	return "folder.allocated." + c.Space
}

func (c AllocPath) ShouldSnapshot() bool {
	return true
}

func (c AllocPath) CommandID() string {
	if c.Key == "" {
		return ""
	}
	return fmt.Sprintf("folder.allocate/%s/%s/%s", c.Space, c.Extension, c.Key)
}

func (c AllocPath) Validate(
	current *ledger.Aggregate,
) error {
	_, err := c.Path(current)
	return err
}

func (c AllocPath) EmitEvent(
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

func (c AllocPath) Path(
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
