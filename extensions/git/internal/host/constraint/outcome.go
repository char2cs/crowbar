package constraint

import (
	"go.bytecodealliance.org/cm"

	witconstraints "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/constraints"
)

type outcome = cm.Result[witconstraints.Error, struct{}, witconstraints.Error]
