package ceiling

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/entry"
)

type candidate struct {
	ent        *entry.Entry
	lastActive time.Time
	state      entry.State
	detached   bool
	idle       bool
}

func candidateOf(
	ent *entry.Entry,
) (
	c candidate,
) {
	ent.Mu.Lock()
	defer ent.Mu.Unlock()
	c = candidate{ent: ent, lastActive: ent.LastActive, state: ent.State}
	if ent.State != entry.Live || ent.Command {
		return c
	}
	s := ent.Live()
	c.detached = s.AttachedCount() == 0
	c.idle = c.detached && s.IsIdle()
	return c
}
