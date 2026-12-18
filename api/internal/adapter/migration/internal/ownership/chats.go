package ownership

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type Chats interface {
	Chats(ctx context.Context, h home.Home) ([]chat.Record, error)
}
