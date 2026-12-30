package submission

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
)

type sender struct{}

func WithSender(
	ctx context.Context,
	author background.Author,
) context.Context {
	return context.WithValue(ctx, sender{}, author)
}

func SenderOf(
	ctx context.Context,
) background.Author {
	author, _ := ctx.Value(sender{}).(background.Author)
	return author.OrPerson()
}
