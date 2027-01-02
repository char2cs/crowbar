package recovery

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type recovering struct {
	thread interface {
		Recover(ctx context.Context) error
	}
	reconcile interface {
		Run(ctx context.Context) error
	}
	moves interface {
		Resume(ctx context.Context) error
	}
	prompt interface {
		HoldQueueOnBoot(ctx context.Context) error
		SettleOnBoot(ctx context.Context) error
	}
	records interface {
		List(ctx context.Context) ([]record.Record, error)
	}
	parked interface {
		Failing(ctx context.Context) ([]string, error)
		Restarted(ctx context.Context, threadID string) error
	}
}

func (r recovering) Run(
	ctx context.Context,
) error {
	return errors.Join(
		r.prompt.HoldQueueOnBoot(ctx),
		r.thread.Recover(ctx),
		r.reconcile.Run(ctx),
		r.moves.Resume(ctx),
		r.prompt.SettleOnBoot(ctx),
		r.clearParked(ctx),
	)
}

func (r recovering) clearParked(
	ctx context.Context,
) error {
	failing, err := r.parked.Failing(ctx)
	if err != nil {
		return fmt.Errorf("agent: recover: list parked reports: %w", err)
	}
	if len(failing) == 0 {
		return nil
	}
	records, err := r.records.List(ctx)
	if err != nil {
		return fmt.Errorf("agent: recover: list threads: %w", err)
	}
	var failures []error
	for _, found := range records {
		if slices.Contains(failing, found.ID) {
			failures = append(failures, r.parked.Restarted(ctx, found.ID))
		}
	}
	return errors.Join(failures...)
}
