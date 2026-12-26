package surface

import (
	"go.bytecodealliance.org/cm"

	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
)

type outcome = cm.Result[witdecorations.Error, struct{}, witdecorations.Error]
