package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
)

type EventReader interface {
	Get(
		ctx context.Context,
		id string,
	) (
		chat.Chat,
		error,
	)
	GetMany(
		ctx context.Context,
		ids []string,
	) (
		[]chat.Chat,
		error,
	)
}
