package transcript

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type turnFact struct {
	start           ledger.TurnStarted
	started, failed bool
	startSeq        int64
	startAt         time.Time
	effort          string
}
