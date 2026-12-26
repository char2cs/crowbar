package recoverer

import (
	"context"
	"fmt"
	"slices"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type recovering struct {
	deps Deps
}

func New(
	deps Deps,
) Recoverer {
	return &recovering{deps: deps}
}

const RestartReason = "Crowbar restarted"

func (o *recovering) Recover(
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
		if modelrecord.StateOf(record) != modelrecord.StatePending || !slices.Contains(open, record.ID) {
			continue
		}
		if _, err := o.deps.Failer.Fail(ctx, record.ID, RestartReason); err != nil {
			return fmt.Errorf("thread: recover %s: %w", record.ID, err)
		}
	}
	return nil
}
