package storm

import (
	"time"
)

type Workload struct {
	Caller   Caller
	Host     Host
	Schedule Schedule
	Requests []Keyed
	Every    time.Duration
}
