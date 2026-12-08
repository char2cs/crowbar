package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func Within(
	ctx context.Context,
	built model.Context,
) (
	bounded context.Context,
	cancel context.CancelFunc,
) {
	return context.WithDeadline(ctx, built.Deadline)
}
