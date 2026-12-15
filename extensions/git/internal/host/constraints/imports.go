package constraint

import (
	witconstraints "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/constraints"
	"go.bytecodealliance.org/cm"
)

type Imports struct {
	Set func(
		target witconstraints.Target,
		rules cm.List[witconstraints.Constraint],
	) outcome
	Clear func(target witconstraints.Target) outcome
}
