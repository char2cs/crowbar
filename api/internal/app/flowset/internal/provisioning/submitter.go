package provisioning

import (
	"context"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
)

type submitter struct {
	flow interface {
		Run(
			ctx context.Context,
			req newthread.CreateRequest,
		) error
	}
	running *sync.WaitGroup
}

func NewProvision(
	flow interface {
		Run(
			ctx context.Context,
			req newthread.CreateRequest,
		) error
	},
	running *sync.WaitGroup,
) Provision {
	return &submitter{flow: flow, running: running}
}

func (p *submitter) Submit(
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
