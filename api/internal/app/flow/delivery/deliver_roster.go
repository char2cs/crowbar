package delivery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type DeliverRoster interface {
	Subscribing() []extension.ID
	Subscribes(
		ctx context.Context,
		id extension.ID,
		name event.Name,
	) (
		bool,
		error,
	)
}
