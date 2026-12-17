package variant

import (
	"context"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const bundledExtensionID = "git"

type Treatment struct {
	Prepare Hook
	Between Hook
	After   StepHook
	Settle  Reconcile
	Refused Refusal
}

func constructors() map[scenario.Variant]func(Session, string) Treatment {
	return map[scenario.Variant]func(Session, string) Treatment{
		scenario.VariantShellRestart:  shellRestartTreatment,
		scenario.VariantNetDrop:       netDropTreatment,
		scenario.VariantExtOff:        extOffTreatment,
		scenario.VariantExtOnAfterOff: extOnAfterOffTreatment,
		scenario.VariantExtCrash:      extCrashTreatment,
		scenario.VariantExtReinstall:  extReinstallTreatment,
	}
}

func treatmentFor(
	session Session,
	job Job,
) Treatment {
	variant := job.Case.Variant
	if step, found := strings.CutPrefix(string(variant), kill9Prefix); found {
		return kill9Treatment(session, step)
	}
	if step, found := strings.CutPrefix(string(variant), shutdownPrefix); found {
		return shutdownTreatment(session, step)
	}
	construct, treated := constructors()[variant]
	if !treated {
		return steadyTreatment()
	}
	return construct(session, extensionOf(job.Scenario))
}

func steadyTreatment() Treatment {
	return Treatment{Prepare: nothing, Between: nothing, After: noStep, Settle: passThrough, Refused: refusesNothing}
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
		if fixture.Extension == sampleFixture {
			return samplePackages()[0].id
		}
		if fixture.Extension != "" {
			return fixture.Extension
		}
	}
	return bundledExtensionID
}
