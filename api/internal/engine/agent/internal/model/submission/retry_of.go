package submission

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/prompt"
)

func RetryOf(
	ctx context.Context,
) string {
	return prompt.RetryOf(ctx)
}

func WithRetryOf(
	ctx context.Context,
	requestID string,
) context.Context {
	return prompt.WithRetryOf(ctx, requestID)
}
