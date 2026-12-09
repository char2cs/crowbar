package model

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func PromptRetryOf(
	ctx context.Context,
) string {
	return domain.PromptRetryOf(ctx)
}
