package submission

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func RetryOf(
	ctx context.Context,
) string {
	return domain.PromptRetryOf(ctx)
}
