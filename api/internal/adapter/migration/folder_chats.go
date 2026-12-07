package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain"
)

type FolderChats interface {
	Chats(ctx context.Context, h home.Home) ([]domain.Chat, error)
}
