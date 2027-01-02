package submission

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/prompt"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func FromPerson(
	ctx context.Context,
) bool {
	return prompt.FromPerson(ctx)
}

func WithPerson(
	ctx context.Context,
) context.Context {
	return prompt.WithPerson(ctx)
}

func Mentions(
	ctx context.Context,
	text string,
) (
	threadIDs []string,
) {
	if !FromPerson(ctx) {
		return nil
	}
	return thread.Mentioned(text)
}
