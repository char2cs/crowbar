package migration

import (
	"time"
)

type ChatledgerLegacySubagent struct {
	ID, TurnID, ChatID, AgentType, Messages string
	Seq                                     int64
	StartedAt                               time.Time
	EndedAt                                 *time.Time
}
