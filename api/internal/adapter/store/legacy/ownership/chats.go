package ownership

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type Chats interface {
	Chats(ctx context.Context, h home.Home) ([]legacy.ChatRecord, error)
}
