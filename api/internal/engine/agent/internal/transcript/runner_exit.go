package transcript

import "time"

type RunnerExit struct {
	RunnerID, Reason string
	ExitCode         int
	At               time.Time
}
