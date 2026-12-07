package migration

import (
	"time"
)

type ChatledgerLegacyTool struct {
	ID, TurnID, ChatID, Name, Kind, Locations, Target, RequestRef, ResultRef, Diff, Status, Error, SubagentID string
	Seq                                                                                                       int64
	DurationMS                                                                                                int
	StartedAt                                                                                                 time.Time
	EndedAt                                                                                                   *time.Time
}
