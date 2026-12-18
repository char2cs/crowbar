package capability

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type CapabilitiesView struct {
	Record     thread.Record
	Descriptor *spawn.AliasDescriptor
}
