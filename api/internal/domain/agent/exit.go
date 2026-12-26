package agent

const (
	ExitStopped           = "stopped"
	ExitExited            = "exited"
	ExitConnectionLost    = "connection_lost"
	ExitTransportOverflow = "transport_overflow"
	ExitDaemonRestart     = "daemon_restart"
	ExitResumeFailed      = "resume_failed"
	ExitSpawnFailed       = "spawn_failed"
	ExitDisplaced         = "displaced"
	ExitRetracted         = "retracted"
	ExitMoved             = "moved"
	ExitRebound           = "rebound"
	ExitUnviewed          = "unviewed"
)
