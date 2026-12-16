//go:build tinygo

package importset

import (
	witconstraints "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/constraints"
	"github.com/char2cs/crowbar/extensions/git/internal/host/constraint"
)

func constraintImports() constraint.Imports {
	return constraint.Imports{
		Set:   witconstraints.Set,
		Clear: witconstraints.Clear,
	}
}
