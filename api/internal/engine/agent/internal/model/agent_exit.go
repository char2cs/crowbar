package model

import "github.com/char2cs/crowbar/api/internal/domain"

const (
	AgentExitStopped           = domain.AgentExitStopped
	AgentExitConnectionLost    = domain.AgentExitConnectionLost
	AgentExitTransportOverflow = domain.AgentExitTransportOverflow
	AgentExitResumeFailed      = domain.AgentExitResumeFailed
	AgentExitSpawnFailed       = domain.AgentExitSpawnFailed
	AgentExitDisplaced         = domain.AgentExitDisplaced
	AgentExitRetracted         = domain.AgentExitRetracted
)
