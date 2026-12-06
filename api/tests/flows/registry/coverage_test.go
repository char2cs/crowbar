package registry_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func passed(
	id scenario.ID,
	platform registry.Platform,
	surface scenario.Surface,
	variant scenario.Variant,
) registry.Result {
	return registry.Result{ID: id, Platform: platform, Surface: surface, Variant: variant, Passed: true}
}

func TestCoverage(t *testing.T) {
	const twoSurfaces = "api, shell"
	flows := loadRegistry(t)
	files := fstest.MapFS{
		"THR/UF-THR-03.yaml": &fstest.MapFile{Data: []byte(scenarioSource("UF-THR-03", twoSurfaces, "steady, shell-restart"))},
		"GIT/UF-GIT-05.yaml": &fstest.MapFile{Data: []byte(scenarioSource("UF-GIT-05", "api", ""))},
	}
	found, err := registry.LoadScenarios(files)
	require.NoError(t, err)
	var all []registry.Result
	for _, platform := range registry.Platforms() {
		all = append(all,
			passed("UF-THR-03", platform, "api", "steady"),
			passed("UF-THR-03", platform, "api", "shell-restart"),
			passed("UF-THR-03", platform, "shell", "steady"),
			passed("UF-THR-03", platform, "shell", "shell-restart"),
			passed("UF-GIT-05", platform, "api", "steady"),
		)
	}
	failedShell := registry.Result{ID: "UF-THR-03", Platform: registry.PlatformMacOS, Surface: "shell", Variant: "steady"}
	withoutMacGit := all[:len(all)-1]
	held := loadQuarantine(t, quarantineSource)
	none := registry.Quarantine{}

	tests := []struct {
		name        string
		held        registry.Quarantine
		results     []registry.Result
		wantOverall registry.Tally
		wantThr     registry.Tally
		wantEngine  registry.Tally
		wantGitExt  registry.Tally
	}{
		{
			name: "everything passed", held: none, results: all,
			wantOverall: registry.Tally{Covered: 2, Total: 2}, wantThr: registry.Tally{Covered: 1, Total: 1},
			wantEngine: registry.Tally{Covered: 1, Total: 1}, wantGitExt: registry.Tally{Covered: 1, Total: 1},
		},
		{
			name: "no results", held: none,
			wantOverall: registry.Tally{Total: 2}, wantThr: registry.Tally{Total: 1},
			wantEngine: registry.Tally{Total: 1}, wantGitExt: registry.Tally{Total: 1},
		},
		{
			name: "one platform missing", held: none, results: withoutMacGit,
			wantOverall: registry.Tally{Covered: 1, Total: 2}, wantThr: registry.Tally{Covered: 1, Total: 1},
			wantEngine: registry.Tally{Covered: 1, Total: 1}, wantGitExt: registry.Tally{Total: 1},
		},
		{
			name: "later failure overrides an earlier pass", held: none, results: append(slicesCopy(all), failedShell),
			wantOverall: registry.Tally{Covered: 1, Total: 2}, wantThr: registry.Tally{Total: 1},
			wantEngine: registry.Tally{Total: 1}, wantGitExt: registry.Tally{Covered: 1, Total: 1},
		},
		{
			name: "quarantined counts as uncovered", held: held, results: all,
			wantOverall: registry.Tally{Covered: 1, Total: 2}, wantThr: registry.Tally{Total: 1},
			wantEngine: registry.Tally{Total: 1}, wantGitExt: registry.Tally{Covered: 1, Total: 1},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			report := registry.Coverage(flows, found, tc.held, tc.results)
			require.Equal(t, tc.wantOverall, report.Overall)
			require.Equal(t, tc.wantThr, report.Areas["THR"])
			require.Equal(t, tc.wantEngine, report.Destinations[registry.DestinationEngine])
			require.Equal(t, tc.wantGitExt, report.Destinations[registry.DestinationGit])
			require.NotContains(t, report.Areas, "THR-24")
			require.NotContains(t, report.Destinations, registry.DestinationRetired)
		})
	}
}

func TestCoverageWithoutScenario(t *testing.T) {
	flows := loadRegistry(t)
	report := registry.Coverage(flows, registry.Scenarios{}, registry.Quarantine{}, nil)
	require.Equal(t, registry.Tally{Total: 2}, report.Overall)
}

func slicesCopy(results []registry.Result) []registry.Result {
	return append([]registry.Result(nil), results...)
}
