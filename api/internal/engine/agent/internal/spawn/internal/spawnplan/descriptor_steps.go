package spawnplan

import (
	"maps"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runstep"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func collectSteps(
	count int,
	at func(index int) runstep.Step,
) (
	steps []runstep.Step,
) {
	steps = make([]runstep.Step, count)
	for index := range steps {
		steps[index] = at(index)
	}
	return steps
}

func mcpSteps(
	d *descriptor.Descriptor,
) []runstep.Step {
	return collectSteps(len(d.MCPInject), func(index int) runstep.Step {
		step := d.MCPInject[index]
		return runstep.Step{Verb: step.Verb, Args: step.Args}
	})
}

func configSteps(
	d *descriptor.Descriptor,
) []runstep.Step {
	return collectSteps(len(d.ConfigInjection), func(index int) runstep.Step {
		step := d.ConfigInjection[index]
		return runstep.Step{Verb: step.Verb, Args: step.Args}
	})
}

func hooksSteps(
	d *descriptor.Descriptor,
) []runstep.Step {
	return collectSteps(len(d.HooksInjection), func(index int) runstep.Step {
		step := d.HooksInjection[index]
		return runstep.Step{Verb: step.Verb, Args: step.Args}
	})
}

func addDirSteps(
	d *descriptor.Descriptor,
) []runstep.Step {
	return collectSteps(len(d.AddDirs), func(index int) runstep.Step {
		step := d.AddDirs[index]
		return runstep.Step{Verb: step.Verb, Args: step.Args}
	})
}

func clonedFreshSteps(
	d *descriptor.Descriptor,
) []runstep.Step {
	fresh := d.Presentation.PromptSubmit.Fresh
	return collectSteps(len(fresh), func(index int) runstep.Step {
		return clonedStep(fresh[index].Verb, fresh[index].Args)
	})
}

func clonedResumeSteps(
	d *descriptor.Descriptor,
) []runstep.Step {
	resume := d.Presentation.PromptSubmit.Resume
	return collectSteps(len(resume), func(index int) runstep.Step {
		return clonedStep(resume[index].Verb, resume[index].Args)
	})
}

func clonedStep(
	verb string,
	args map[string]any,
) runstep.Step {
	copied := make(map[string]any, len(args))
	maps.Copy(copied, args)
	return runstep.Step{Verb: verb, Args: copied}
}
