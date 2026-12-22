package provisioning

import (
	"context"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Reprovision interface {
	Retry(
		ctx context.Context,
		thread thread.ID,
	) error
}

type reprovision struct {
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
	return &reprovision{flow: flow, running: running}
}

func (r *reprovision) Retry(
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
