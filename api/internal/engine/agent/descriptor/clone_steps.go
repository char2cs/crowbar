package descriptor

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func CloneSteps(steps []InjectStep) []InjectStep {
	return spec.CloneSteps(steps)
}
