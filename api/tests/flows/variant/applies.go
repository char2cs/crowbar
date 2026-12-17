package variant

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const (
	kill9Prefix    = "engine-kill9-"
	shutdownPrefix = "engine-shutdown-"
)

func providerAreas() []string {
	return []string{"THR", "PRV", "TOL", "HST"}
}

func extensionFlow(
	entry registry.Entry,
	declared scenario.Scenario,
) bool {
	return entry.Destination == registry.DestinationGit || hasSampleExtension(declared)
}

func sampleOnly(
	_ registry.Entry,
	declared scenario.Scenario,
) bool {
	return hasSampleExtension(declared)
}

func fileWriter(
	_ registry.Entry,
	declared scenario.Scenario,
) bool {
	return writesFiles(declared)
}

func providerArea(
	entry registry.Entry,
	_ scenario.Scenario,
) bool {
	return slices.Contains(providerAreas(), entry.Area)
}

func rules() map[scenario.Variant]func(registry.Entry, scenario.Scenario) bool {
	return map[scenario.Variant]func(registry.Entry, scenario.Scenario) bool{
		scenario.VariantExtOff:        extensionFlow,
		scenario.VariantExtOnAfterOff: extensionFlow,
		scenario.VariantExtCrash:      extensionFlow,
		scenario.VariantExtReinstall:  sampleOnly,
		scenario.VariantDiskFull:      fileWriter,
		scenario.VariantSlowFS:        fileWriter,
		scenario.VariantProviderHang:  providerArea,
		scenario.VariantNetDrop:       providerArea,
	}
}

func applies(
	variant scenario.Variant,
	entry registry.Entry,
	declared scenario.Scenario,
) bool {
	if strings.HasPrefix(string(variant), kill9Prefix) || strings.HasPrefix(string(variant), shutdownPrefix) {
		return writesState(declared)
	}
	rule, constrained := rules()[variant]
	return !constrained || rule(entry, declared)
}

func hasSampleExtension(
	declared scenario.Scenario,
) bool {
	return slices.ContainsFunc(declared.Given, func(fixture scenario.Fixture) bool {
		return fixture.Extension != ""
	})
}

func writesState(
	declared scenario.Scenario,
) bool {
	return slices.ContainsFunc(declared.When, func(step scenario.Step) bool {
		sends := step.Post != nil || step.CLI != nil
		types := step.Key != "" || step.Type != "" || isPointerStep(step) || step.Paste != nil
		return sends || types
	})
}

func writesFiles(
	declared scenario.Scenario,
) bool {
	return slices.ContainsFunc(declared.Then, func(check scenario.Check) bool {
		return check.File != nil
	})
}
