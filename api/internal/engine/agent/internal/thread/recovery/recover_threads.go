package recovery

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

const RestartReason = "Crowbar restarted"

func (o *Recoverer) Recover(
	ctx context.Context,
) error {
	open, err := o.deps.Operations.OpenCreates(ctx)
	if err != nil {
		return fmt.Errorf("thread: recover: open operations: %w", err)
	}
	records, err := o.deps.Records.List(ctx)
	if err != nil {
		return fmt.Errorf("thread: recover: list: %w", err)
	}
	for _, record := range records {
		if state.Of(record) != state.Pending || !slices.Contains(open, record.ID) {
			continue
		}
		if _, err := o.deps.Failer.Fail(ctx, record.ID, RestartReason); err != nil {
			return fmt.Errorf("thread: recover %s: %w", record.ID, err)
		}
	}
	return nil
}
