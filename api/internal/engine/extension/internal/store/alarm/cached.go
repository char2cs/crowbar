package alarm

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

const (
	loadFailure = "extension: read alarms: %w"
	saveFailure = "extension: keep alarm %s: %w"
	dropFailure = "extension: drop alarm %s: %w"
)

type cached struct {
	records Records
	mu      sync.Mutex
	held    map[string]map[string]Record
}

func (c *cached) Put(
	ctx context.Context,
	record Record,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.load(ctx); err != nil {
		return err
	}
	if err := c.records.Save(ctx, record); err != nil {
		return fmt.Errorf(saveFailure, record.ID, err)
	}
	c.keep(record)
	return nil
}

func (c *cached) Drop(
	ctx context.Context,
	record Record,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.load(ctx); err != nil {
		return err
	}
	if c.held[record.Owner][record.ID].Receipt != record.Receipt {
		return nil
	}
	if err := c.records.Delete(ctx, record.ID); err != nil {
		return fmt.Errorf(dropFailure, record.ID, err)
	}
	delete(c.held[record.Owner], record.ID)
	return nil
}

func (c *cached) Of(
	ctx context.Context,
	owner extension.ID,
) (
	records []Record,
	err error,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err = c.load(ctx); err != nil {
		return nil, err
	}
	return inOrder(c.held[owner.String()]), nil
}

func (c *cached) All(
	ctx context.Context,
) (
	records []Record,
	err error,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err = c.load(ctx); err != nil {
		return nil, err
	}
	for _, owner := range slices.Sorted(maps.Keys(c.held)) {
		records = append(records, inOrder(c.held[owner])...)
	}
	return records, nil
}

func (c *cached) load(
	ctx context.Context,
) error {
	if c.held != nil {
		return nil
	}
	stored, err := c.records.FindAll(ctx)
	if err != nil {
		return fmt.Errorf(loadFailure, err)
	}
	c.held = map[string]map[string]Record{}
	for _, record := range stored {
		c.keep(record)
	}
	return nil
}

func (c *cached) keep(
	record Record,
) {
	if c.held[record.Owner] == nil {
		c.held[record.Owner] = map[string]Record{}
	}
	c.held[record.Owner][record.ID] = record
}

func inOrder(
	held map[string]Record,
) []Record {
	return slices.SortedFunc(maps.Values(held), func(
		first Record,
		second Record,
	) int {
		return cmp.Or(cmp.Compare(first.AtMs, second.AtMs), cmp.Compare(first.ID, second.ID))
	})
}
