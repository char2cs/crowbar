package migration

import (
	"time"
)

type ChatledgerLegacyChoice struct {
	ID, TurnID, ChatID, Kind, PromptID, ToolID, ToolName, Title, Question, Mode string
	Options, Questions, Schema, Resolution, AnsweredOptionIDs                   string
	Multi                                                                       bool
	Seq                                                                         int64
	At                                                                          time.Time
	ResolvedAt                                                                  *time.Time
}
