package bound

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/deadline"
)

func Within(
	ctx context.Context,
	built model.Context,
) (
	bounded context.Context,
	cancel context.CancelFunc,
) {
	return Until(ctx, built.Deadline)
}

func Until(
	ctx context.Context,
	at time.Time,
) (
	bounded context.Context,
	cancel context.CancelFunc,
) {
	return context.WithDeadline(deadline.With(ctx, at), at)
}
