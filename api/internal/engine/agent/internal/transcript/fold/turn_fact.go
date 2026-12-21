package fold

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

type turnFact struct {
	start           session.TurnStarted
	Started, failed bool
	startSeq        int64
	startAt         time.Time
	effort          string
}
