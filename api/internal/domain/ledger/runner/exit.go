package runner

import "time"

type Exit struct {
	RunnerID, Reason string
	ExitCode         int
	At               time.Time
}
