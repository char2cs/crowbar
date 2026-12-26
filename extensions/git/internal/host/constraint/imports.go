package constraint

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	witconstraints "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/constraints"
)

type Imports struct {
	Release handover.Release
	Set     func(
		target witconstraints.Target,
		rules cm.List[witconstraints.Constraint],
	) outcome
	Clear func(target witconstraints.Target) outcome
}
