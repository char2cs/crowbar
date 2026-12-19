package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
)

type EventLister interface {
	List(
		ctx context.Context,
	) (
		[]chat.Chat,
		error,
	)
	ListBySpace(
		ctx context.Context,
		spaceID string,
	) (
		[]chat.Chat,
		error,
	)
}
