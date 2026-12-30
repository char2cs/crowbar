package surface

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/guest/handover"

	witdecorations "github.com/char2cs/crowbar/extensions/guest/bindings/crowbar/extension/decorations"
)

type Imports struct {
	Release handover.Release
	Get     func(
		target witdecorations.Target,
		surface string,
	) cm.List[witdecorations.Decoration]
	Set func(
		target witdecorations.Target,
		surface string,
		items cm.List[witdecorations.Decoration],
	) outcome
	Clear func(
		target witdecorations.Target,
		surface string,
	) outcome
}
