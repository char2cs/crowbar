package turn

import (
	"time"
)

type Subagent struct {
	ID, TurnID, ChatID, AgentType, Messages string
	Seq                                     int64
	StartedAt                               time.Time
	EndedAt                                 *time.Time
}
