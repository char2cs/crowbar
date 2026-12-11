package delivery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type DeliverBus interface {
	Subscribe(
		ctx context.Context,
		subscriber string,
		from map[string]int64,
		handler func(ctx context.Context, fact event.Fact) error,
	) error
}
