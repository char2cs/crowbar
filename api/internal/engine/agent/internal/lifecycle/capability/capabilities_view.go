package capability

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type CapabilitiesView struct {
	Record     record.Record
	Descriptor *spawn.AliasDescriptor
}
