package descriptor

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

type Expr = spec.Expr

func Paths(paths ...string) Expr {
	return spec.Paths(paths...)
}
