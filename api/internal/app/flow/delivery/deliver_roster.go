package delivery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type DeliverRoster interface {
	Subscribing() []domain.ExtensionID
	Subscribes(
		ctx context.Context,
		id domain.ExtensionID,
		name event.Name,
	) (
		bool,
		error,
	)
}
