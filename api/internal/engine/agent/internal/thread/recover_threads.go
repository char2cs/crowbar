package thread

import (
	"context"
	"fmt"
	"slices"
)

const RestartReason = "Crowbar restarted"

func (t *Thread) Recover(
	ctx context.Context,
) error {
	open, err := t.deps.Operations.OpenCreates(ctx)
	if err != nil {
		return fmt.Errorf("thread: recover: open operations: %w", err)
	}
	records, err := t.deps.Records.List(ctx)
	if err != nil {
		return fmt.Errorf("thread: recover: list: %w", err)
	}
	for _, record := range records {
		if stateOf(record) != StatePending || !slices.Contains(open, record.ID) {
			continue
		}
		if _, err := t.Fail(ctx, record.ID, RestartReason); err != nil {
			return fmt.Errorf("thread: recover %s: %w", record.ID, err)
		}
	}
	return nil
}
