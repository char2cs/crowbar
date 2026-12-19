package transcript

import (
	"github.com/char2cs/crowbar/api/internal/domain/chat"
)

type turnShown struct {
	order, seq int64
	turn       chat.LedgerTurn
}
