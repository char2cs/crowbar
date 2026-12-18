package treat

import (
	"context"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/variant/bundled"
	"github.com/char2cs/crowbar/api/tests/flows/variant/matrix"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

const bundledExtensionID = "git"

type Treatment struct {
	Prepare stage.Hook
	Between stage.Hook
	After   stage.StepHook
	Settle  stage.Reconcile
	Refused refuse.Refusal
}

func constructors() map[condition.Variant]func(stage.Session, string) Treatment {
	return map[condition.Variant]func(stage.Session, string) Treatment{
		condition.VariantShellRestart:  shellRestartTreatment,
		condition.VariantNetDrop:       netDropTreatment,
		condition.VariantExtOff:        extOffTreatment,
		condition.VariantExtOnAfterOff: extOnAfterOffTreatment,
		condition.VariantExtCrash:      extCrashTreatment,
		condition.VariantExtReinstall:  extReinstallTreatment,
	}
}

func TreatmentFor(
	session stage.Session,
	job verdict.Job,
) Treatment {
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

func steadyTreatment() Treatment {
	return Treatment{Prepare: nothing, Between: nothing, After: noStep, Settle: passThrough, Refused: refuse.RefusesNothing}
}

func noStep(
	context.Context,
	string,
) error {
	return nil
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
