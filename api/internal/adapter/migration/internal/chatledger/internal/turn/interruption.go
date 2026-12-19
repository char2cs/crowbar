package turn

import (
	"time"
)

type Interruption struct {
	ID, TurnID, ChatID, Kind, Detail string
	Seq, DisplayOrder                int64
	At                               time.Time
	ResolvedAt                       *time.Time
}
