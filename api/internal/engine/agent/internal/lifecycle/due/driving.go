package due

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
)

type driving struct {
	ready      func(st ledger.State) bool
	execute    func(ctx context.Context, threadID string) (ran bool, err error)
	finished   func(ctx context.Context, threadID string) error
	background presence.Background
}

func NewDrive(
	ready func(st ledger.State) bool,
	execute func(ctx context.Context, threadID string) (ran bool, err error),
	finished func(ctx context.Context, threadID string) error,
	background presence.Background,
) Drive {
	return &driving{ready: ready, execute: execute, finished: finished, background: background}
}

func (d *driving) Changed(
	threadID string,
	st ledger.State,
) {
	if d.ready(st) {
		d.Later(context.Background(), threadID)
	}
}

func (d *driving) Later(
	ctx context.Context,
	threadID string,
) {
	d.background.Run(ctx, func(ctx context.Context) {
		if err := d.run(ctx, threadID); err != nil {
			slog.WarnContext(ctx, "lifecycle: what waited for a quiet thread failed", "thread_id", threadID, "err", err)
		}
	})
}

func (d *driving) run(
	ctx context.Context,
	threadID string,
) error {
	if err := d.finished(ctx, threadID); err != nil {
		return err
	}
	_, err := d.execute(ctx, threadID)
	return err
}
