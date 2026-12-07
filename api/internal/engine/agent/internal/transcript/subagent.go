package transcript

import (
	"time"
)

type Subagent struct {
	Scope, SpawnToolID, Type, Title, Result string
	Status                                  SubagentStatus
	TurnID                                  string
	StartedAt                               time.Time
	EndedAt                                 time.Time
	Usage                                   SubagentUsage
	Seq, EndSeq                             int64

	runnerID  string
	outlived  bool
	forgotten bool
}
