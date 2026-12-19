package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
)

type EventStore interface {
	Send(
		ctx context.Context,
		command any,
	) (
		chat.Chat,
		error,
	)
	SendWait(
		ctx context.Context,
		command any,
	) (
		chat.Chat,
		error,
	)
	Forget(
		ctx context.Context,
		id string,
	) error
}
