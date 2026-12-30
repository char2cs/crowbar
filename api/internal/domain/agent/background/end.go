package background

type End string

const (
	EndNone        End = ""
	EndDone        End = "done"
	EndStopped     End = "stopped"
	EndInterrupted End = "interrupted"
	EndLimit       End = "limit"
	EndTimedOut    End = "timed-out"
	EndFailed      End = "failed"
)
