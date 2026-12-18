package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type CapabilitiesView struct {
	Record     record.Record
	Descriptor *spawn.AliasDescriptor
}
