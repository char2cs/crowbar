package exit

import "github.com/char2cs/crowbar/api/internal/domain"

const (
	Exited            = domain.AgentExitExited
	DaemonRestart     = domain.AgentExitDaemonRestart
	Moved             = domain.AgentExitMoved
	Rebound           = domain.AgentExitRebound
	Unviewed          = domain.AgentExitUnviewed
	Stopped           = domain.AgentExitStopped
	ConnectionLost    = domain.AgentExitConnectionLost
	TransportOverflow = domain.AgentExitTransportOverflow
	ResumeFailed      = domain.AgentExitResumeFailed
	SpawnFailed       = domain.AgentExitSpawnFailed
	Displaced         = domain.AgentExitDisplaced
	Retracted         = domain.AgentExitRetracted
)
