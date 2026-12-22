package matrix_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry/entry"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/matrix"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

func writer(
	id kind.ID,
	surfaces []kind.Surface,
	variants ...condition.Variant,
) scenario.Scenario {
	return scenario.Scenario{
		ID:       id,
		Surfaces: surfaces,
		Variants: variants,
		When:     []script.Step{{Post: &invoke.Call{Action: "thread.create"}}},
		Then:     []script.Check{{File: &invoke.FileCheck{Path: "README.md"}}},
	}
}

func entryOf(
	id kind.ID,
	destination entry.Destination,
) entry.Entry {
	return entry.Entry{ID: id, Area: id.Area(), Destination: destination}
}

func names(
	cases []verdict.Case,
) (
	listed []string,
) {
	for _, c := range cases {
		listed = append(listed, string(c.Surface)+"|"+string(c.Variant))
	}
	return listed
}

func TestExpand(t *testing.T) {
	apiOnly := []kind.Surface{kind.SurfaceAPI}
	tests := []struct {
		name  string
		entry entry.Entry
		given scenario.Scenario
		want  []string
	}{
		{
			name:  "steady is always present",
			entry: entryOf("UF-SPC-01", entry.DestinationEngine),
			given: writer("UF-SPC-01", apiOnly),
			want:  []string{"api|steady"},
		},
		{
			name:  "declared steady is not doubled",
			entry: entryOf("UF-SPC-01", entry.DestinationEngine),
			given: writer("UF-SPC-01", apiOnly, condition.VariantSteady, condition.VariantDiskFull),
			want:  []string{"api|steady", "api|disk-full"},
		},
		{
			name:  "every surface gets every variant",
			entry: entryOf("UF-THR-03", entry.DestinationEngine),
			given: writer("UF-THR-03", []kind.Surface{kind.SurfaceAPI, kind.SurfaceCLI}, "engine-kill9-tool.started", condition.VariantProviderHang),
			want: []string{
				"api|steady", "api|engine-kill9-tool.started", "api|provider-hang",
				"cli|steady", "cli|engine-kill9-tool.started", "cli|provider-hang",
			},
		},
		{
			name:  "shell restart only on the shell surface",
			entry: entryOf("UF-SPC-02", entry.DestinationShell),
			given: writer("UF-SPC-02", []kind.Surface{kind.SurfaceAPI, kind.SurfaceShell}, condition.VariantShellRestart),
			want:  []string{"api|steady", "shell|steady", "shell|shell-restart"},
		},
		{
			name:  "extension variants on a git ext flow",
			entry: entryOf("UF-GIT-05", entry.DestinationGit),
			given: writer("UF-GIT-05", apiOnly, condition.VariantExtOff, condition.VariantExtOnAfterOff, condition.VariantExtCrash),
			want:  []string{"api|steady", "api|ext-off", "api|ext-on-after-off", "api|ext-crash"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cases, err := matrix.Expand(tc.entry, tc.given)
			require.NoError(t, err)
			require.Equal(t, tc.want, names(cases))
		})
	}
}

func TestExpandRefusesVariantsThatDoNotApply(t *testing.T) {
	apiOnly := []kind.Surface{kind.SurfaceAPI}
	reader := writer("UF-SPC-01", apiOnly, condition.VariantDiskFull)
	reader.When = []script.Step{{Get: &invoke.Call{Action: "space.list"}}}
	reader.Then = []script.Check{{Stream: "space.changed"}}
	sample := writer("UF-EXT-08", apiOnly, condition.VariantExtReinstall)
	sample.Given = []arrange.Fixture{{Extension: "sample"}}
	tests := []struct {
		name    string
		entry   entry.Entry
		given   scenario.Scenario
		wantErr error
	}{
		{name: "kill9 on a flow that writes state", entry: entryOf("UF-SPC-01", entry.DestinationEngine), given: writer("UF-SPC-01", apiOnly, "engine-kill9-x")},
		{name: "kill9 on a read-only flow", entry: entryOf("UF-SPC-01", entry.DestinationEngine), given: scenario.Scenario{ID: "UF-SPC-01", Surfaces: apiOnly, Variants: []condition.Variant{"engine-kill9-x"}, When: []script.Step{{Get: &invoke.Call{Action: "a"}}}}, wantErr: matrix.ErrNotApplicable},
		{name: "disk-full without file writes", entry: entryOf("UF-SPC-01", entry.DestinationEngine), given: reader, wantErr: matrix.ErrNotApplicable},
		{name: "ext-off on an Engine flow", entry: entryOf("UF-SPC-01", entry.DestinationEngine), given: writer("UF-SPC-01", apiOnly, condition.VariantExtOff), wantErr: matrix.ErrNotApplicable},
		{name: "ext-crash on a git ext flow", entry: entryOf("UF-GIT-05", entry.DestinationGit), given: writer("UF-GIT-05", apiOnly, condition.VariantExtCrash)},
		{name: "reinstall on bundled git", entry: entryOf("UF-GIT-05", entry.DestinationGit), given: writer("UF-GIT-05", apiOnly, condition.VariantExtReinstall), wantErr: matrix.ErrNotApplicable},
		{name: "reinstall on a sample extension flow", entry: entryOf("UF-EXT-08", entry.DestinationEngine), given: sample},
		{name: "provider-hang in THR", entry: entryOf("UF-THR-03", entry.DestinationEngine), given: writer("UF-THR-03", apiOnly, condition.VariantProviderHang)},
		{name: "net-drop in HST", entry: entryOf("UF-HST-01", entry.DestinationEngine), given: writer("UF-HST-01", apiOnly, condition.VariantNetDrop)},
		{name: "net-drop in SPC", entry: entryOf("UF-SPC-01", entry.DestinationEngine), given: writer("UF-SPC-01", apiOnly, condition.VariantNetDrop), wantErr: matrix.ErrNotApplicable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := matrix.Expand(tc.entry, tc.given)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestExpandDropsEngineFaultsWhenTheAppOwnsTheEngine(t *testing.T) {
	surfaces := []kind.Surface{kind.SurfaceAPI, kind.SurfaceShell, kind.SurfacePane}
	owned := []arrange.Fixture{{Engine: &arrange.EngineFixture{Owner: arrange.OwnerApp}}}
	tests := []struct {
		name  string
		given []arrange.Fixture
		want  []string
	}{
		{
			name:  "the app owns the engine",
			given: owned,
			want: []string{
				"api|steady", "api|engine-kill9-x", "api|engine-shutdown-x", "api|provider-hang",
				"shell|steady", "shell|provider-hang",
				"pane|steady", "pane|provider-hang",
			},
		},
		{
			name: "the harness owns the engine",
			want: []string{
				"api|steady", "api|engine-kill9-x", "api|engine-shutdown-x", "api|provider-hang",
				"shell|steady", "shell|engine-kill9-x", "shell|engine-shutdown-x", "shell|provider-hang",
				"pane|steady", "pane|engine-kill9-x", "pane|engine-shutdown-x", "pane|provider-hang",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			declared := writer("UF-THR-03", surfaces, "engine-kill9-x", "engine-shutdown-x", condition.VariantProviderHang)
			declared.Given = tc.given
			cases, err := matrix.Expand(entryOf("UF-THR-03", entry.DestinationEngine), declared)
			require.NoError(t, err)
			require.Equal(t, tc.want, names(cases))
		})
	}
}
