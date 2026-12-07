package terminal

import "time"

type candidate struct {
	ent        *sessionEntry
	lastActive time.Time
	state      sessionState
	detached   bool
	idle       bool
}
