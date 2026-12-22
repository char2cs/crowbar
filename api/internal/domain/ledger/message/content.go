package message

import (
	"time"
)

type Content struct {
	Key       Key
	Text      string
	Settled   bool
	FirstSeq  int64
	SettleSeq int64
	SettledAt time.Time
	Phase     string
	At        time.Time
}
