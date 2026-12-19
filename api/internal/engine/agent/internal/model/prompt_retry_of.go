package model

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/prompt"
)

func PromptRetryOf(
	ctx context.Context,
) string {
	return prompt.RetryOf(ctx)
}
