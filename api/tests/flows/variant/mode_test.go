package variant_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestParseMode(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		want    variant.Mode
		wantErr error
	}{
		{name: "pr", text: "pr", want: variant.ModePullRequest},
		{name: "nightly", text: "nightly", want: variant.ModeNightly},
		{name: "unknown", text: "weekly", wantErr: variant.ErrUnknownMode},
		{name: "empty", text: "", wantErr: variant.ErrUnknownMode},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := variant.ParseMode(tc.text)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}

func pick(
	cases []variant.Case,
	indexes []int,
) (
	picked []variant.Case,
) {
	for _, index := range indexes {
		picked = append(picked, cases[index])
	}
	return picked
}

func TestSelect(t *testing.T) {
	cases := []variant.Case{
		{ID: "UF-SPC-03", Surface: scenario.SurfaceAPI, Variant: scenario.VariantSteady},
		{ID: "UF-SPC-03", Surface: scenario.SurfaceAPI, Variant: scenario.VariantDiskFull},
		{ID: "UF-SPC-03", Surface: scenario.SurfaceCLI, Variant: scenario.VariantSteady},
		{ID: "UF-SPC-03", Surface: scenario.SurfaceShell, Variant: scenario.VariantSteady},
		{ID: "UF-SPC-01", Surface: scenario.SurfaceShell, Variant: scenario.VariantSteady},
		{ID: "UF-SPC-01", Surface: scenario.SurfacePane, Variant: scenario.VariantSteady},
		{ID: "UF-SPC-01", Surface: scenario.SurfaceShell, Variant: scenario.VariantShellRestart},
	}
	tests := []struct {
		name  string
		mode  variant.Mode
		smoke []scenario.ID
		want  []int
	}{
		{name: "pull request keeps steady headless and the smoke set", mode: variant.ModePullRequest, smoke: []scenario.ID{"UF-SPC-01"}, want: []int{0, 2, 4, 5}},
		{name: "pull request with another smoke set", mode: variant.ModePullRequest, smoke: []scenario.ID{"UF-SPC-03"}, want: []int{0, 2, 3}},
		{name: "pull request with an empty smoke set", mode: variant.ModePullRequest, want: []int{0, 2}},
		{name: "nightly keeps everything", mode: variant.ModeNightly, want: []int{0, 1, 2, 3, 4, 5, 6}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, pick(cases, tc.want), variant.Select(cases, tc.mode, tc.smoke))
		})
	}
}

func TestModeDeadline(t *testing.T) {
	require.Equal(t, 12*time.Minute, variant.ModePullRequest.Deadline())
	require.Equal(t, 40*time.Minute, variant.ModeNightly.Deadline())
}
