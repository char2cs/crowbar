package settle

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
)

func Uncertain(
	ctx context.Context,
	stage string,
	cause error,
) error {
	attrs := []any{"stage", stage}
	if cause != nil {
		attrs = append(attrs, "err", cause)
	}
	slog.ErrorContext(ctx, "prompt: delivery outcome is uncertain", attrs...)
	return refusal.ErrOutcomeUnknown
}
