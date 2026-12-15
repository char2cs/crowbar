package constraint

import (
	witconstraints "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/constraints"
	"go.bytecodealliance.org/cm"
)

type outcome = cm.Result[witconstraints.Error, struct{}, witconstraints.Error]
