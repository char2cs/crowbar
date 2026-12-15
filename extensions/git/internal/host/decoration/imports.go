package decoration

import (
	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	"go.bytecodealliance.org/cm"
)

type Imports struct {
	Get func(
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
