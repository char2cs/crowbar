package provisioning

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type retrier struct {
	flow interface {
		Retry(
			ctx context.Context,
			thread thread.ID,
		) error
	}
	background *Background
}

func NewReprovision(
	flow interface {
		Retry(
			ctx context.Context,
			thread thread.ID,
		) error
	},
	background *Background,
) Reprovision {
	return &retrier{flow: flow, background: background}
}

func (r *retrier) Retry(
	ctx context.Context,
	id thread.ID,
) error {
	r.background.Run(ctx, func(ctx context.Context) {
		if err := r.flow.Retry(ctx, id); err != nil {
			slog.Warn("app: reprovision thread", "thread", id, "err", err)
		}
	})
	return nil
}
