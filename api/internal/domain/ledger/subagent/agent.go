package subagent

import (
	"time"
)

type Agent struct {
	Scope, SpawnToolID, Type, Title, Result string
	Status                                  Status
	TurnID                                  string
	StartedAt                               time.Time
	EndedAt                                 time.Time
	Usage                                   Usage
	Seq, EndSeq                             int64

	runnerID  string
	outlived  bool
	forgotten bool
}

func (a Agent) settled() bool {
	switch a.Status {
	case Failed, Interrupted, Abandoned:
		return true
	case Done:
		return a.Result != ""
	case Starting, Running:
		return false
	}
	return false
}
