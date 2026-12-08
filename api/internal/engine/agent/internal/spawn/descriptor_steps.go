package spawn

import (
	"maps"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func collectSteps(
	count int,
	at func(index int) Step,
) (
	steps []Step,
) {
	steps = make([]Step, count)
	for index := range steps {
		steps[index] = at(index)
	}
	return steps
}

func mcpSteps(
	d *descriptor.Descriptor,
) []Step {
	return collectSteps(len(d.MCPInject), func(index int) Step {
		step := d.MCPInject[index]
		return Step{Verb: step.Verb, Args: step.Args}
	})
}

func configSteps(
	d *descriptor.Descriptor,
) []Step {
	return collectSteps(len(d.ConfigInjection), func(index int) Step {
		step := d.ConfigInjection[index]
		return Step{Verb: step.Verb, Args: step.Args}
	})
}

func hooksSteps(
	d *descriptor.Descriptor,
) []Step {
	return collectSteps(len(d.HooksInjection), func(index int) Step {
		step := d.HooksInjection[index]
		return Step{Verb: step.Verb, Args: step.Args}
	})
}

func addDirSteps(
	d *descriptor.Descriptor,
) []Step {
	return collectSteps(len(d.AddDirs), func(index int) Step {
		step := d.AddDirs[index]
		return Step{Verb: step.Verb, Args: step.Args}
	})
}

func clonedFreshSteps(
	d *descriptor.Descriptor,
) []Step {
	fresh := d.Presentation.PromptSubmit.Fresh
	return collectSteps(len(fresh), func(index int) Step {
		return clonedStep(fresh[index].Verb, fresh[index].Args)
	})
}

func clonedResumeSteps(
	d *descriptor.Descriptor,
) []Step {
	resume := d.Presentation.PromptSubmit.Resume
	return collectSteps(len(resume), func(index int) Step {
		return clonedStep(resume[index].Verb, resume[index].Args)
	})
}

func clonedStep(
	verb string,
	args map[string]any,
) Step {
	copied := make(map[string]any, len(args))
	maps.Copy(copied, args)
	return Step{Verb: verb, Args: copied}
}
