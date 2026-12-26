package disrupt

import (
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
)

type Workload struct {
	Caller   link.Caller
	Host     Host
	Schedule Schedule
	Requests []Keyed
	Every    time.Duration
}
