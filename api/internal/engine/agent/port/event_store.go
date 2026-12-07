package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type EventStore interface {
	Send(
		ctx context.Context,
		command any,
	) (
		domain.Chat,
		error,
	)
	SendWait(
		ctx context.Context,
		command any,
	) (
		domain.Chat,
		error,
	)
	Forget(
		ctx context.Context,
		id string,
	) error
}
