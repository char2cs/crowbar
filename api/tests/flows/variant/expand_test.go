package variant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func writer(
	id scenario.ID,
	surfaces []scenario.Surface,
	variants ...scenario.Variant,
) scenario.Scenario {
	return scenario.Scenario{
		ID:       id,
		Surfaces: surfaces,
		Variants: variants,
		When:     []scenario.Step{{Post: &scenario.Call{Action: "thread.create"}}},
		Then:     []scenario.Check{{File: &scenario.FileCheck{Path: "README.md"}}},
	}
}

func entryOf(
	id scenario.ID,
	destination registry.Destination,
) registry.Entry {
	return registry.Entry{ID: id, Area: id.Area(), Destination: destination}
}

func names(
	cases []variant.Case,
) (
	listed []string,
) {
	for _, c := range cases {
		listed = append(listed, string(c.Surface)+"|"+string(c.Variant))
	}
	return listed
}

func TestExpand(t *testing.T) {
	apiOnly := []scenario.Surface{scenario.SurfaceAPI}
	tests := []struct {
		name  string
		entry registry.Entry
		given scenario.Scenario
		want  []string
	}{
		{
			name:  "steady is always present",
			entry: entryOf("UF-SPC-01", registry.DestinationEngine),
			given: writer("UF-SPC-01", apiOnly),
			want:  []string{"api|steady"},
		},
		{
			name:  "declared steady is not doubled",
			entry: entryOf("UF-SPC-01", registry.DestinationEngine),
			given: writer("UF-SPC-01", apiOnly, scenario.VariantSteady, scenario.VariantDiskFull),
			want:  []string{"api|steady", "api|disk-full"},
		},
		{
			name:  "every surface gets every variant",
			entry: entryOf("UF-THR-03", registry.DestinationEngine),
			given: writer("UF-THR-03", []scenario.Surface{scenario.SurfaceAPI, scenario.SurfaceCLI}, "engine-kill9-tool.started", scenario.VariantProviderHang),
			want: []string{
				"api|steady", "api|engine-kill9-tool.started", "api|provider-hang",
				"cli|steady", "cli|engine-kill9-tool.started", "cli|provider-hang",
			},
		},
		{
			name:  "shell restart only on the shell surface",
			entry: entryOf("UF-SPC-02", registry.DestinationShell),
			given: writer("UF-SPC-02", []scenario.Surface{scenario.SurfaceAPI, scenario.SurfaceShell}, scenario.VariantShellRestart),
			want:  []string{"api|steady", "shell|steady", "shell|shell-restart"},
		},
		{
			name:  "extension variants on a git ext flow",
			entry: entryOf("UF-GIT-05", registry.DestinationGit),
			given: writer("UF-GIT-05", apiOnly, scenario.VariantExtOff, scenario.VariantExtOnAfterOff, scenario.VariantExtCrash),
			want:  []string{"api|steady", "api|ext-off", "api|ext-on-after-off", "api|ext-crash"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cases, err := variant.Expand(tc.entry, tc.given)
			require.NoError(t, err)
			require.Equal(t, tc.want, names(cases))
		})
	}
}

func TestExpandRefusesVariantsThatDoNotApply(t *testing.T) {
	apiOnly := []scenario.Surface{scenario.SurfaceAPI}
	reader := writer("UF-SPC-01", apiOnly, scenario.VariantDiskFull)
	reader.When = []scenario.Step{{Get: &scenario.Call{Action: "space.list"}}}
	reader.Then = []scenario.Check{{Stream: "space.changed"}}
	sample := writer("UF-EXT-08", apiOnly, scenario.VariantExtReinstall)
	sample.Given = []scenario.Fixture{{Extension: "sample"}}
	tests := []struct {
		name    string
		entry   registry.Entry
		given   scenario.Scenario
		wantErr error
	}{
		{name: "kill9 on a flow that writes state", entry: entryOf("UF-SPC-01", registry.DestinationEngine), given: writer("UF-SPC-01", apiOnly, "engine-kill9-x")},
		{name: "kill9 on a read-only flow", entry: entryOf("UF-SPC-01", registry.DestinationEngine), given: scenario.Scenario{ID: "UF-SPC-01", Surfaces: apiOnly, Variants: []scenario.Variant{"engine-kill9-x"}, When: []scenario.Step{{Get: &scenario.Call{Action: "a"}}}}, wantErr: variant.ErrNotApplicable},
		{name: "disk-full without file writes", entry: entryOf("UF-SPC-01", registry.DestinationEngine), given: reader, wantErr: variant.ErrNotApplicable},
		{name: "ext-off on an Engine flow", entry: entryOf("UF-SPC-01", registry.DestinationEngine), given: writer("UF-SPC-01", apiOnly, scenario.VariantExtOff), wantErr: variant.ErrNotApplicable},
		{name: "ext-crash on a git ext flow", entry: entryOf("UF-GIT-05", registry.DestinationGit), given: writer("UF-GIT-05", apiOnly, scenario.VariantExtCrash)},
		{name: "reinstall on bundled git", entry: entryOf("UF-GIT-05", registry.DestinationGit), given: writer("UF-GIT-05", apiOnly, scenario.VariantExtReinstall), wantErr: variant.ErrNotApplicable},
		{name: "reinstall on a sample extension flow", entry: entryOf("UF-EXT-08", registry.DestinationEngine), given: sample},
		{name: "provider-hang in THR", entry: entryOf("UF-THR-03", registry.DestinationEngine), given: writer("UF-THR-03", apiOnly, scenario.VariantProviderHang)},
		{name: "net-drop in HST", entry: entryOf("UF-HST-01", registry.DestinationEngine), given: writer("UF-HST-01", apiOnly, scenario.VariantNetDrop)},
		{name: "net-drop in SPC", entry: entryOf("UF-SPC-01", registry.DestinationEngine), given: writer("UF-SPC-01", apiOnly, scenario.VariantNetDrop), wantErr: variant.ErrNotApplicable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := variant.Expand(tc.entry, tc.given)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}
