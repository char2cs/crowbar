package provisioning

import (
	"context"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type retrier struct {
	flow interface {
		Retry(
			ctx context.Context,
			thread thread.ID,
		) error
	}
	running *sync.WaitGroup
}

func NewReprovision(
	flow interface {
		Retry(
			ctx context.Context,
			thread thread.ID,
		) error
	},
	running *sync.WaitGroup,
) Reprovision {
	return &retrier{flow: flow, running: running}
}

func (r *retrier) Retry(
	ctx context.Context,
	id thread.ID,
) error {
	r.running.Go(func() {
		if err := r.flow.Retry(context.WithoutCancel(ctx), id); err != nil {
			slog.Warn("app: reprovision thread", "thread", id, "err", err)
		}
	})
	return nil
}
