package delivery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type PresenceBus interface {
	Head(
		ctx context.Context,
	) (
		heads domain.ReadCursor,
		err error,
	)
	Subscribe(
		ctx context.Context,
		subscriber string,
		from map[string]int64,
		handler func(ctx context.Context, fact event.Fact) error,
	) error
}
