package event

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
)

type Lister interface {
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
