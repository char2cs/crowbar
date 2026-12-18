package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type DueBus interface {
	Follow(
		ctx context.Context,
		subscriber string,
		handler func(ctx context.Context, fact event.Fact) error,
	) error
}
