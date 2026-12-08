package descriptor

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"

func Join(paths ...string) ExprAlternative {
	return spec.Join(paths...)
}
