package spawnplan

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnarg"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnplan/stepverb"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func PrependArgs(
	d *descriptor.Descriptor,
	ctx template.Values,
	plan *spawn.Plan,
) {
	args := make([]string, len(d.Spawn.Args))
	for index, arg := range d.Spawn.Args {
		args[index] = spawnarg.Expand(arg, ctx)
	}
	plan.Argv = append(args, plan.Argv...)
}

func Inject(
	d *descriptor.Descriptor,
	ctx template.Values,
	plan *spawn.Plan,
	extra []spawn.Step,
) error {
	steps := slices.Concat(mcpSteps(d), configSteps(d), hooksSteps(d), addDirSteps(d), extra)
	return applySteps(steps, ctx, plan)
}

func injectWith(
	d *descriptor.Descriptor,
	ctx template.Values,
	plan *spawn.Plan,
	injected []string,
	extra []spawn.Step,
) error {
	if err := Inject(d, ctx, plan, nil); err != nil {
		return err
	}
	plan.Argv = append(plan.Argv, injected...)
	return applySteps(extra, ctx, plan)
}

func InjectServe(
	d *descriptor.Descriptor,
	ctx template.Values,
	plan *spawn.Plan,
	extra []spawn.Step,
) error {
	steps := slices.Concat(mcpSteps(d), configSteps(d), extra)
	return applySteps(steps, ctx, plan)
}

func WriteMCPFiles(
	d *descriptor.Descriptor,
	ctx template.Values,
) error {
	for _, step := range mcpSteps(d) {
		if step.Verb != stepverb.VerbWriteFile {
			continue
		}
		if err := stepverb.ApplyStep(step, ctx, nil); err != nil {
			return err
		}
	}
	return nil
}

func applySteps(
	steps []spawn.Step,
	ctx template.Values,
	plan *spawn.Plan,
) error {
	for _, step := range steps {
		if err := stepverb.ApplyStep(step, ctx, plan); err != nil {
			return err
		}
	}
	return nil
}
