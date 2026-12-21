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
		wrapped.Process = budgetProcess{Host: imports.Process, budget: budget}
	}
	if imports.Net != nil {
		wrapped.Net = budgetNet{Host: imports.Net, budget: budget}
	}
	if imports.Secret != nil {
		wrapped.Secret = budgetSecret{Host: imports.Secret, budget: budget}
	}
	if imports.Fs != nil {
		wrapped.Fs = budgetFs{Host: imports.Fs, budget: budget}
	}
	return wrapped
}
