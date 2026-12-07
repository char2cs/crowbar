package ledger

import (
	"time"
)

type PendingAsk struct {
	Ask
	TurnID, Scope string
	Seq           int64
	At            time.Time
}
