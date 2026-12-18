package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	threadattached "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/attached"
)

type promptAttached struct {
	attached *threadattached.Attached[*spawn.AliasDescriptor]
}

func (p promptAttached) Attached(
	runnerID string,
) bool {
	_, attached := p.attached.Get(runnerID)
	return attached
}
