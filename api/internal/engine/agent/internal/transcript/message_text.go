package transcript

import (
	"time"
)

type MessageText struct {
	Key       MessageKey
	Text      string
	Settled   bool
	FirstSeq  int64
	SettleSeq int64
	SettledAt time.Time
	Phase     string
	At        time.Time
}
