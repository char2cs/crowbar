package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

const (
	AgentExitExited            = agent.ExitExited
	AgentExitDaemonRestart     = agent.ExitDaemonRestart
	AgentExitMoved             = agent.ExitMoved
	AgentExitRebound           = agent.ExitRebound
	AgentExitUnviewed          = agent.ExitUnviewed
	AgentExitStopped           = agent.ExitStopped
	AgentExitConnectionLost    = agent.ExitConnectionLost
	AgentExitTransportOverflow = agent.ExitTransportOverflow
	AgentExitResumeFailed      = agent.ExitResumeFailed
	AgentExitSpawnFailed       = agent.ExitSpawnFailed
	AgentExitDisplaced         = agent.ExitDisplaced
	AgentExitRetracted         = agent.ExitRetracted
)
