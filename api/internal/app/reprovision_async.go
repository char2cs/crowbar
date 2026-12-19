package app

import (
	"context"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
)

type reprovisionAsync struct {
	flow    *newthread.Reprovision
	running *sync.WaitGroup
}

func (r *reprovisionAsync) Retry(
	ctx context.Context,
	thread thread.ID,
) error {
	r.running.Go(func() {
		if err := r.flow.Retry(context.WithoutCancel(ctx), thread); err != nil {
			slog.Warn("app: reprovision thread", "thread", thread, "err", err)
		}
	})
	return nil
}
