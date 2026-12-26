package provisioning

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
)

type submitter struct {
	flow interface {
		Run(
			ctx context.Context,
			req newthread.CreateRequest,
		) error
	}
	background *Background
}

func NewProvision(
	flow interface {
		Run(
			ctx context.Context,
			req newthread.CreateRequest,
		) error
	},
	background *Background,
) Provision {
	return &submitter{flow: flow, background: background}
}

func (p *submitter) Submit(
	ctx context.Context,
	req newthread.CreateRequest,
) error {
	p.background.Run(ctx, func(ctx context.Context) {
		if err := p.flow.Run(ctx, req); err != nil {
			slog.Warn("app: provision thread", "thread", req.ID, "err", err)
		}
	})
	return nil
}
