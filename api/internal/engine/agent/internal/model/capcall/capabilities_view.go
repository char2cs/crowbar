package capcall

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type CapabilitiesView struct {
	Record     record.Record
	Descriptor *descriptor.Descriptor
}
