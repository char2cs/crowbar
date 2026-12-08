package descriptor

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"

func Decoded(
	path string,
	inner string,
) ExprAlternative {
	return spec.Decoded(path, inner)
}
