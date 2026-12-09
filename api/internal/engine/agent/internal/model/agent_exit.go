package model

import "github.com/char2cs/crowbar/api/internal/domain"

const (
	AgentExitExited            = domain.AgentExitExited
	AgentExitDaemonRestart     = domain.AgentExitDaemonRestart
	AgentExitMoved             = domain.AgentExitMoved
	AgentExitRebound           = domain.AgentExitRebound
	AgentExitUnviewed          = domain.AgentExitUnviewed
	AgentExitStopped           = domain.AgentExitStopped
	AgentExitConnectionLost    = domain.AgentExitConnectionLost
	AgentExitTransportOverflow = domain.AgentExitTransportOverflow
	AgentExitResumeFailed      = domain.AgentExitResumeFailed
	AgentExitSpawnFailed       = domain.AgentExitSpawnFailed
	AgentExitDisplaced         = domain.AgentExitDisplaced
	AgentExitRetracted         = domain.AgentExitRetracted
)
