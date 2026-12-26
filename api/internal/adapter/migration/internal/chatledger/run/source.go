package run

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
)

type Source interface {
	Ids(ctx context.Context) ([]string, error)
	Load(
		ctx context.Context,
		id string,
	) (
		chat.Chat,
		error,
	)
	Close() error
}
