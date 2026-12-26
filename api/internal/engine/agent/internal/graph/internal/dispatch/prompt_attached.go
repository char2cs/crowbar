package dispatch

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
)

type promptAttached struct {
	attached binding.Attached[*spawn.AliasDescriptor]
}

func (p promptAttached) Attached(
	runnerID string,
) bool {
	_, attached := p.attached.Get(runnerID)
	return attached
}
