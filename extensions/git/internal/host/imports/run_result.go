package imports

import (
	"go.bytecodealliance.org/cm"

	witprocess "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/process"
)

type runResult = cm.Result[witprocess.ErrorShape, uint32, witprocess.Error]
