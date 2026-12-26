package runtime

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func CheckSpawnCommand(d *spec.Descriptor) error {
	if d.Spawn.Cmd == "" {
		return text.Invalid(d.ID, "missing spawn.cmd")
	}
	if !d.Spawn.InteractiveRequired {
		return text.Invalid(d.ID, "must set spawn.interactive_required")
	}
	return nil
}
