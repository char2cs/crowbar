package rule

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func checkSpawnCommand(d *spec.Descriptor) error {
	if d.Spawn.Cmd == "" {
		return invalid(d.ID, "missing spawn.cmd")
	}
	if !d.Spawn.InteractiveRequired {
		return invalid(d.ID, "must set spawn.interactive_required")
	}
	return nil
}
