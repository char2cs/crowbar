package surface

import (
	"go.bytecodealliance.org/cm"

	witdecorations "github.com/char2cs/crowbar/extensions/guest/bindings/crowbar/extension/decorations"
)

type outcome = cm.Result[witdecorations.Error, struct{}, witdecorations.Error]
