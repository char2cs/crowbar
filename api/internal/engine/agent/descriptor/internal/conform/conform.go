package conform

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/load"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/probe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/providerport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/tui"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const (
	stepStatic = "static"
	stepSetup  = "setup"
)

func Conform(
	ctx context.Context,
	factory providerport.Factory,
	raw []byte,
	opts live.Options,
	icons *svgicon.Validator,
) (report live.Result) {
	report.Summary = Validate(raw, icons)
	if !report.Summary.OK() {
		report.Steps = []step.Outcome{step.Fail(stepStatic, "fix the static findings first")}
		return report
	}
	descriptor, _ := load.Check(raw)
	report.Steps = runLive(ctx, factory, descriptor, opts.WithDefaults())
	return report
}

func runLive(
	ctx context.Context,
	factory providerport.Factory,
	descriptor *spec.Descriptor,
	opts live.Options,
) []step.Outcome {
	session, err := live.New(ctx, factory, descriptor, opts)
	if err != nil {
		return []step.Outcome{step.Fail(stepSetup, err.Error())}
	}
	defer session.Close(ctx)
	steps := []step.Outcome{timed[probe.Host](ctx, session, probe.Binary)}
	if steps[0].Status == step.StatusFail {
		return steps
	}
	steps = append(steps, timed[probe.Host](ctx, session, probe.Version), timed[probe.Host](ctx, session, probe.Flags))
	steps = append(steps, tui.Boot(ctx, session)...)
	return append(steps, timed[tui.Host](ctx, session, tui.ResumeUnknown), timed[probe.Host](ctx, session, probe.ServeAPI))
}

func timed[H any](
	ctx context.Context,
	host H,
	run func(context.Context, H) step.Outcome,
) step.Outcome {
	return step.Timed(ctx, func(ctx context.Context) step.Outcome { return run(ctx, host) })
}
