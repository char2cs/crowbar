package ask

import "time"

type Pending struct {
	Ask
	TurnID, Scope string
	Seq           int64
	At            time.Time
}
