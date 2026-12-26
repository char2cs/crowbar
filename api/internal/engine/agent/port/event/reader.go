package event

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
)

type Reader interface {
	Get(
		ctx context.Context,
		id string,
	) (
		chat.Chat,
		error,
	)
}
