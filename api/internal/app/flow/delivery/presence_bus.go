package delivery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

type PresenceBus interface {
	Head(
		ctx context.Context,
	) (
		heads journal.Cursor,
		err error,
	)
	Subscribe(
		ctx context.Context,
		subscriber string,
		from map[string]int64,
		handler func(ctx context.Context, fact event.Fact) error,
	) error
}
