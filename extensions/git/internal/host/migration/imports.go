package migration

import (
	binding "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/migration"
	"go.bytecodealliance.org/cm"
)

type Imports struct {
	Handoff func() cm.Result[binding.ErrorShape, cm.List[cm.Tuple[string, cm.List[uint8]]], binding.Error]
}
