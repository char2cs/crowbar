package command

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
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
	current *store.Aggregate,
) error {
	_, err := c.Path(current)
	return err
}

func (c AllocPath) EmitEvent(
	current *store.Aggregate,
) store.Aggregate {
	next := unchanged(current, c.Space)
	path, err := c.Path(current)
	if err != nil {
		return next
	}
	next.Allocations = append(slices.Clone(next.Allocations), store.AllocationRecord{
		Space:     c.Space,
		Path:      path,
		Extension: c.Extension,
	})
	return next
}

func (c AllocPath) Path(
	current *store.Aggregate,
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
	generation := nextGeneration(unchanged(current, c.Space), base)
	return base + generationSeparator + strconv.FormatUint(generation, 10), nil
}
