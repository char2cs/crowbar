package wrap

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/internal/block"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func Imports(
	imports wit.Imports,
	budget block.Suspender,
) (
	wrapped wit.Imports,
) {
	wrapped = imports
	if imports.Process != nil {
		wrapped.Process = budgetProcess{Process: imports.Process, budget: budget}
	}
	if imports.Net != nil {
		wrapped.Net = budgetNet{Net: imports.Net, budget: budget}
	}
	if imports.Secret != nil {
		wrapped.Secret = budgetSecret{Secret: imports.Secret, budget: budget}
	}
	if imports.Fs != nil {
		wrapped.Fs = budgetFs{Fs: imports.Fs, budget: budget}
	}
	return wrapped
}
