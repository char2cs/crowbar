package run

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatimport"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type Deps struct {
	OpenSource func(ctx context.Context, h home.Home) (Source, error)
	Chat       func(chat chat.Chat, owner chatimport.Owner) (chatimport.Result, error)
	AtRest     func(st ledger.State, adopted map[string]struct{}) error
	Adopted    func(chat chat.Chat) map[string]struct{}
}
