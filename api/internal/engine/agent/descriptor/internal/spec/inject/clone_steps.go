package inject

import (
	"maps"
)

func CloneSteps(steps []Step) (out []Step) {
	out = make([]Step, len(steps))
	for i, step := range steps {
		args := make(map[string]any, len(step.Args))
		maps.Copy(args, step.Args)
		out[i] = Step{Verb: step.Verb, Args: args}
	}
	return out
}
