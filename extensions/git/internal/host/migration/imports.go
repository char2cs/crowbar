package migration

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/guest/handover"

	binding "github.com/char2cs/crowbar/extensions/guest/bindings/crowbar/extension/migration"
)

type Imports struct {
	Release handover.Release
	Handoff func() cm.Result[binding.ErrorShape, cm.List[cm.Tuple[string, cm.List[uint8]]], binding.Error]
}
