package spawn

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func PrependArgs(
	d *descriptor.Descriptor,
	ctx model.TemplateCtx,
	plan *model.SpawnPlan,
) {
	args := make([]string, len(d.Spawn.Args))
	for index, arg := range d.Spawn.Args {
		args[index] = Expand(arg, ctx)
	}
	plan.Argv = append(args, plan.Argv...)
}

func Inject(
	d *descriptor.Descriptor,
	ctx model.TemplateCtx,
	plan *model.SpawnPlan,
	extra []Step,
) error {
	steps := slices.Concat(mcpSteps(d), configSteps(d), hooksSteps(d), addDirSteps(d), extra)
	return applySteps(steps, ctx, plan)
}

func InjectServe(
	d *descriptor.Descriptor,
	ctx model.TemplateCtx,
	plan *model.SpawnPlan,
	extra []Step,
) error {
	steps := slices.Concat(mcpSteps(d), configSteps(d), extra)
	return applySteps(steps, ctx, plan)
}

func WriteMCPFiles(
	d *descriptor.Descriptor,
	ctx model.TemplateCtx,
) error {
	for _, step := range mcpSteps(d) {
		if step.Verb != verbWriteFile {
			continue
		}
		if err := applyStep(step, ctx, nil); err != nil {
			return err
		}
	}
	return nil
}

func applySteps(
	steps []Step,
	ctx model.TemplateCtx,
	plan *model.SpawnPlan,
) error {
	for _, step := range steps {
		if err := applyStep(step, ctx, plan); err != nil {
			return err
		}
	}
	return nil
}

func InsertOptions(
	argv []string,
	options []string,
) []string {
	end := slices.Index(argv, optionsEnd)
	if end < 0 {
		return append(argv, options...)
	}
	return slices.Concat(argv[:end], options, argv[end:])
}
