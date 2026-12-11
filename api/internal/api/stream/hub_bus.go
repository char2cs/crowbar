package stream

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type HubBus interface {
	Subscribe(
		ctx context.Context,
		subscriber string,
		from map[string]int64,
		handler func(ctx context.Context, fact event.Fact) error,
	) error
}
