package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

type FolderChats interface {
	Chats(ctx context.Context, h home.Home) ([]legacyChatRecord, error)
}
