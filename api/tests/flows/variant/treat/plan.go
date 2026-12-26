package treat

import (
	"context"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/bundled"
	"github.com/char2cs/crowbar/api/tests/flows/variant/matrix"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

const (
	bundledExtensionID = "git"
	halves             = 2
)

type Plan struct {
	Prepare stage.Hook
	Between stage.BoundaryHook
	Attempt func(ctx context.Context, step script.Step, run stage.Hook) error
	After   stage.StepHook
	Settle  stage.Reconcile
	Refused refuse.Refusal
}

func constructors() map[condition.Variant]func(stage.Session, string) Plan {
	return map[condition.Variant]func(stage.Session, string) Plan{
		condition.VariantShellRestart:  shellRestartTreatment,
		condition.VariantDiskFull:      diskFullTreatment,
		condition.VariantNetDrop:       netDropTreatment,
		condition.VariantExtOff:        extOffTreatment,
		condition.VariantExtOnAfterOff: extOnAfterOffTreatment,
		condition.VariantExtCrash:      extCrashTreatment,
		condition.VariantExtReinstall:  extReinstallTreatment,
	}
}

func For(
	session stage.Session,
	job verdict.Job,
) Plan {
	variant := job.Case.Variant
	if step, found := strings.CutPrefix(string(variant), matrix.Kill9Prefix); found {
		return kill9Treatment(session, step)
	}
	if step, found := strings.CutPrefix(string(variant), matrix.ShutdownPrefix); found {
		return shutdownTreatment(session, step)
	}
	construct, treated := constructors()[variant]
	if !treated {
		return steadyTreatment()
	}
	return construct(session, extensionOf(job.Scenario))
}

func steadyTreatment() Plan {
	return Plan{Prepare: nothing, Between: noBoundary, Attempt: once, After: noStep, Settle: passThrough, Refused: refuse.Nothing}
}

func noStep(
	context.Context,
	string,
) error {
	return nil
}

func noBoundary(
	context.Context,
	int,
	int,
) error {
	return nil
}

func once(
	ctx context.Context,
	_ script.Step,
	run stage.Hook,
) error {
	return run(ctx)
}

func nothing(
	context.Context,
) error {
	return nil
}

func passThrough(
	_ context.Context,
	whenErr error,
) error {
	return whenErr
}

func extensionOf(
	declared scenario.Scenario,
) string {
	for _, fixture := range declared.Given {
		if fixture.Extension == bundled.SampleFixture {
			return bundled.SampleExtensionID
		}
		if fixture.Extension != "" {
			return fixture.Extension
		}
	}
	return bundledExtensionID
}
