package app

import (
	"context"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
)

type provisionAsync struct {
	flow interface {
		Run(
			ctx context.Context,
			req newthread.CreateRequest,
		) error
	}
	running *sync.WaitGroup
}

func (p *provisionAsync) Submit(
	ctx context.Context,
	req newthread.CreateRequest,
) error {
	p.running.Go(func() {
		if err := p.flow.Run(context.WithoutCancel(ctx), req); err != nil {
			slog.Warn("app: provision thread", "thread", req.ID, "err", err)
		}
	})
	return nil
}
