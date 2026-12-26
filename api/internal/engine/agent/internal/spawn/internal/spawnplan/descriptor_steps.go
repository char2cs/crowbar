package spawnplan

import (
	"maps"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
)

func collectSteps(
	count int,
	at func(index int) spawn.Step,
) (
	steps []spawn.Step,
) {
	steps = make([]spawn.Step, count)
	for index := range steps {
		steps[index] = at(index)
	}
	return steps
}

func mcpSteps(
	d *descriptor.Descriptor,
) []spawn.Step {
	return collectSteps(len(d.MCPInject), func(index int) spawn.Step {
		step := d.MCPInject[index]
		return spawn.Step{Verb: step.Verb, Args: step.Args}
	})
}

func configSteps(
	d *descriptor.Descriptor,
) []spawn.Step {
	return collectSteps(len(d.ConfigInjection), func(index int) spawn.Step {
		step := d.ConfigInjection[index]
		return spawn.Step{Verb: step.Verb, Args: step.Args}
	})
}

func hooksSteps(
	d *descriptor.Descriptor,
) []spawn.Step {
	return collectSteps(len(d.HooksInjection), func(index int) spawn.Step {
		step := d.HooksInjection[index]
		return spawn.Step{Verb: step.Verb, Args: step.Args}
	})
}

func addDirSteps(
	d *descriptor.Descriptor,
) []spawn.Step {
	return collectSteps(len(d.AddDirs), func(index int) spawn.Step {
		step := d.AddDirs[index]
		return spawn.Step{Verb: step.Verb, Args: step.Args}
	})
}

func clonedFreshSteps(
	d *descriptor.Descriptor,
) []spawn.Step {
	fresh := d.Presentation.PromptSubmit.Fresh
	return collectSteps(len(fresh), func(index int) spawn.Step {
		return clonedStep(fresh[index].Verb, fresh[index].Args)
	})
}

func clonedResumeSteps(
	d *descriptor.Descriptor,
) []spawn.Step {
	resume := d.Presentation.PromptSubmit.Resume
	return collectSteps(len(resume), func(index int) spawn.Step {
		return clonedStep(resume[index].Verb, resume[index].Args)
	})
}

func clonedStep(
	verb string,
	args map[string]any,
) spawn.Step {
	copied := make(map[string]any, len(args))
	maps.Copy(copied, args)
	return spawn.Step{Verb: verb, Args: copied}
}
