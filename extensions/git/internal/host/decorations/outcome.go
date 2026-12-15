package decoration

import (
	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	"go.bytecodealliance.org/cm"
)

type outcome = cm.Result[witdecorations.Error, struct{}, witdecorations.Error]
