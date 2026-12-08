package descriptor

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"

type ExprAlternative = spec.ExprAlternative

func Path(path string) ExprAlternative {
	return spec.Path(path)
}
