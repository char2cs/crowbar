package spawnplan

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runstep"
)

func APIServeArgv(
	d *descriptor.Descriptor,
	ctx model.TemplateCtx,
	extra []runstep.Step,
) (
	argv []string,
	declared bool,
) {
	if len(d.Runtime.API.Serve) == 0 {
		return nil, false
	}
	plan := expandedPlan(d.Runtime.API.Serve, ctx)
	if err := InjectServe(d, ctx, plan, extra); err != nil {
		return nil, false
	}
	return planArgv(plan), true
}

func APIAttachArgv(
	d *descriptor.Descriptor,
	ctx model.TemplateCtx,
	extra []runstep.Step,
) (
	argv []string,
	declared bool,
) {
	if len(d.Runtime.API.Attach) == 0 {
		return nil, false
	}
	plan := expandedPlan(d.Runtime.API.Attach, ctx)
	PrependArgs(d, ctx, plan)
	if err := Inject(d, ctx, plan, extra); err != nil {
		return nil, false
	}
	return planArgv(plan), true
}

func expandedPlan(
	command []string,
	ctx model.TemplateCtx,
) *model.SpawnPlan {
	expanded := make([]string, len(command))
	for index, part := range command {
		expanded[index] = runstep.Expand(part, ctx)
	}
	return &model.SpawnPlan{Executable: expanded[0], Argv: append([]string{}, expanded[1:]...)}
}

func planArgv(
	plan *model.SpawnPlan,
) []string {
	return append([]string{plan.Executable}, plan.Argv...)
}
