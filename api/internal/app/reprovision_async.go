package app

import (
	"context"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type reprovisionAsync struct {
	flow interface {
		Retry(
			ctx context.Context,
			thread thread.ID,
		) error
	}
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
