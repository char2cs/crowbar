package lifecycle

import (
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

type state struct {
	ledgerturn.Turn
	provider, sessionID, persists string
	startSeq, closeSeq            int64
}
