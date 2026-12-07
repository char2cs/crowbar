package migration

import (
	"time"
)

type ChatledgerLegacyTurn struct {
	ID, ChatID, Role, ProviderID, RunnerID, SessionID, Text, Effort, Status, Diff, Plan string
	Seq, DisplayOrder                                                                   int64
	ItemIndex                                                                           int
	StartedAt                                                                           time.Time
	EndedAt                                                                             *time.Time
}
