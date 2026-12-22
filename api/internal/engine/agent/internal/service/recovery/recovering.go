package recovery

import (
	"context"
	"errors"
	"fmt"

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
		SettleOnBoot(ctx context.Context) error
	}
	records interface {
		List(ctx context.Context) ([]record.Record, error)
	}
	parked interface {
		Restarted(ctx context.Context, threadID string) error
	}
}

func (r recovering) Run(
	ctx context.Context,
) error {
	return errors.Join(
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
	records, err := r.records.List(ctx)
	if err != nil {
		return fmt.Errorf("agent: recover: list threads: %w", err)
	}
	var failures []error
	for _, found := range records {
		failures = append(failures, r.parked.Restarted(ctx, found.ID))
	}
	return errors.Join(failures...)
}
