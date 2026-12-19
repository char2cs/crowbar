package registry_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
	"github.com/char2cs/crowbar/api/tests/flows/registry/entry"
	"github.com/char2cs/crowbar/api/tests/flows/registry/result"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func passed(
	id kind.ID,
	platform result.Platform,
	surface kind.Surface,
	variant condition.Variant,
) result.Result {
	return result.Result{ID: id, Platform: platform, Surface: surface, Variant: variant, Passed: true}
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
	var all []result.Result
	for _, platform := range result.Platforms() {
		all = append(all,
			passed("UF-THR-03", platform, "api", "steady"),
			passed("UF-THR-03", platform, "shell", "steady"),
			passed("UF-THR-03", platform, "shell", "shell-restart"),
			passed("UF-GIT-05", platform, "api", "steady"),
		)
	}
	failedShell := result.Result{ID: "UF-THR-03", Platform: result.PlatformMacOS, Surface: "shell", Variant: "steady"}
	withoutMacGit := all[:len(all)-1]
	held := loadQuarantine(t, quarantineSource)
	none := registry.Quarantine{}

	tests := []struct {
		name        string
		held        registry.Quarantine
		results     []result.Result
		wantOverall result.Tally
		wantThr     result.Tally
		wantEngine  result.Tally
		wantGitExt  result.Tally
	}{
		{
			name: "everything passed", held: none, results: all,
			wantOverall: result.Tally{Covered: 2, Total: 2}, wantThr: result.Tally{Covered: 1, Total: 1},
			wantEngine: result.Tally{Covered: 1, Total: 1}, wantGitExt: result.Tally{Covered: 1, Total: 1},
		},
		{
			name: "no results", held: none,
			wantOverall: result.Tally{Total: 2}, wantThr: result.Tally{Total: 1},
			wantEngine: result.Tally{Total: 1}, wantGitExt: result.Tally{Total: 1},
		},
		{
			name: "one platform missing", held: none, results: withoutMacGit,
			wantOverall: result.Tally{Covered: 1, Total: 2}, wantThr: result.Tally{Covered: 1, Total: 1},
			wantEngine: result.Tally{Covered: 1, Total: 1}, wantGitExt: result.Tally{Total: 1},
		},
		{
			name: "later failure overrides an earlier pass", held: none, results: append(slicesCopy(all), failedShell),
			wantOverall: result.Tally{Covered: 1, Total: 2}, wantThr: result.Tally{Total: 1},
			wantEngine: result.Tally{Total: 1}, wantGitExt: result.Tally{Covered: 1, Total: 1},
		},
		{
			name: "quarantined counts as uncovered", held: held, results: all,
			wantOverall: result.Tally{Covered: 1, Total: 2}, wantThr: result.Tally{Total: 1},
			wantEngine: result.Tally{Total: 1}, wantGitExt: result.Tally{Covered: 1, Total: 1},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			report := registry.Coverage(flows, found, tc.held, tc.results)
			require.Equal(t, tc.wantOverall, report.Overall)
			require.Equal(t, tc.wantThr, report.Areas["THR"])
			require.Equal(t, tc.wantEngine, report.Destinations[entry.DestinationEngine])
			require.Equal(t, tc.wantGitExt, report.Destinations[entry.DestinationGit])
			require.NotContains(t, report.Areas, "THR-24")
			require.NotContains(t, report.Destinations, entry.DestinationRetired)
		})
	}
}

func TestCoverageWithoutScenario(t *testing.T) {
	flows := loadRegistry(t)
	report := registry.Coverage(flows, registry.Scenarios{}, registry.Quarantine{}, nil)
	require.Equal(t, result.Tally{Total: 2}, report.Overall)
}

func slicesCopy(results []result.Result) []result.Result {
	return append([]result.Result(nil), results...)
}
