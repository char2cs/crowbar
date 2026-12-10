package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type promptAttached struct {
	attached *thread.LiveAttached[*spawn.AliasDescriptor]
}

func (p promptAttached) Attached(
	runnerID string,
) bool {
	_, attached := p.attached.Get(runnerID)
	return attached
}
