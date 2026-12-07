package migration

import (
	"time"
)

type ChatledgerLegacyInterruption struct {
	ID, TurnID, ChatID, Kind, Detail string
	Seq, DisplayOrder                int64
	At                               time.Time
	ResolvedAt                       *time.Time
}
