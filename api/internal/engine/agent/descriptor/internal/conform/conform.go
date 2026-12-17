package conform

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const (
	stepStatic = "static"
	stepSetup  = "setup"
)

func Conform(
	ctx context.Context,
	factory RuntimeFactory,
	raw []byte,
	opts LiveOptions,
	icons *svgicon.Validator,
) (report LiveReport) {
	report.Report = Validate(raw, icons)
	if !report.Report.OK() {
		report.Steps = []Step{fail(stepStatic, "fix the static findings first")}
		return report
	}
	descriptor, _ := check(raw)
	report.Steps = runLive(ctx, factory, descriptor, opts.withDefaults())
	return report
}

func runLive(
	ctx context.Context,
	factory RuntimeFactory,
	descriptor *spec.Descriptor,
	opts LiveOptions,
) []Step {
	session, err := newLive(ctx, factory, descriptor, opts)
	if err != nil {
		return []Step{fail(stepSetup, err.Error())}
	}
	defer session.close(ctx)
	steps := []Step{timed(ctx, session.binary)}
	if steps[0].Status == StatusFail {
		return steps
	}
	steps = append(steps, timed(ctx, session.version), timed(ctx, session.flags))
	steps = append(steps, session.boot(ctx)...)
	return append(steps, timed(ctx, session.resumeUnknown), timed(ctx, session.apiServe))
}
