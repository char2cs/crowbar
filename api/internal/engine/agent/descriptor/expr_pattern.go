package descriptor

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"

func Pattern(
	from string,
	pattern string,
) (
	ExprAlternative,
	error,
) {
	return spec.Pattern(from, pattern)
}
