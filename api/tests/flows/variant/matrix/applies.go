package matrix

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/registry/entry"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/touch"
)

const (
	Kill9Prefix    = "engine-kill9-"
	ShutdownPrefix = "engine-shutdown-"
)

func providerAreas() []string {
	return []string{"THR", "PRV", "TOL", "HST"}
}

func extensionFlow(
	flow entry.Entry,
	declared scenario.Scenario,
) bool {
	return flow.Destination == entry.DestinationGit || hasSampleExtension(declared)
}

func sampleOnly(
	_ entry.Entry,
	declared scenario.Scenario,
) bool {
	return hasSampleExtension(declared)
}

func fileWriter(
	_ entry.Entry,
	declared scenario.Scenario,
) bool {
	return writesFiles(declared)
}

func providerArea(
	entry entry.Entry,
	_ scenario.Scenario,
) bool {
	return slices.Contains(providerAreas(), entry.Area)
}

func rules() map[condition.Variant]func(entry.Entry, scenario.Scenario) bool {
	return map[condition.Variant]func(entry.Entry, scenario.Scenario) bool{
		condition.VariantExtOff:        extensionFlow,
		condition.VariantExtOnAfterOff: extensionFlow,
		condition.VariantExtCrash:      extensionFlow,
		condition.VariantExtReinstall:  sampleOnly,
		condition.VariantDiskFull:      fileWriter,
		condition.VariantSlowFS:        fileWriter,
		condition.VariantProviderHang:  providerArea,
		condition.VariantNetDrop:       providerArea,
	}
}

func applies(
	variant condition.Variant,
	entry entry.Entry,
	declared scenario.Scenario,
) bool {
	if strings.HasPrefix(string(variant), Kill9Prefix) || strings.HasPrefix(string(variant), ShutdownPrefix) {
		return writesState(declared)
	}
	rule, constrained := rules()[variant]
	return !constrained || rule(entry, declared)
}

func hasSampleExtension(
	declared scenario.Scenario,
) bool {
	return slices.ContainsFunc(declared.Given, func(fixture arrange.Fixture) bool {
		return fixture.Extension != ""
	})
}

func writesState(
	declared scenario.Scenario,
) bool {
	return slices.ContainsFunc(declared.When, func(step script.Step) bool {
		sends := step.Post != nil || step.CLI != nil
		types := step.Key != "" || step.Type != "" || touch.IsPointerStep(step) || step.Paste != nil
		return sends || types
	})
}

func writesFiles(
	declared scenario.Scenario,
) bool {
	return slices.ContainsFunc(declared.Then, func(check script.Check) bool {
		return check.File != nil
	})
}
