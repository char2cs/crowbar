package spec

import "maps"

func CloneSteps(steps []InjectStep) (out []InjectStep) {
	out = make([]InjectStep, len(steps))
	for i, step := range steps {
		args := make(map[string]any, len(step.Args))
		maps.Copy(args, step.Args)
		out[i] = InjectStep{Verb: step.Verb, Args: args}
	}
	return out
}
