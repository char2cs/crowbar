package choice_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/choice"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

func TestParseMode(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		want    choice.Mode
		wantErr error
	}{
		{name: "pr", text: "pr", want: choice.ModePullRequest},
		{name: "nightly", text: "nightly", want: choice.ModeNightly},
		{name: "unknown", text: "weekly", wantErr: choice.ErrUnknownMode},
		{name: "empty", text: "", wantErr: choice.ErrUnknownMode},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := choice.ParseMode(tc.text)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}

func pick(
	cases []verdict.Case,
	indexes []int,
) (
	picked []verdict.Case,
) {
	for _, index := range indexes {
		picked = append(picked, cases[index])
	}
	return picked
}

func TestSelect(t *testing.T) {
	cases := []verdict.Case{
		{ID: "UF-SPC-03", Surface: kind.SurfaceAPI, Variant: condition.VariantSteady},
		{ID: "UF-SPC-03", Surface: kind.SurfaceAPI, Variant: condition.VariantDiskFull},
		{ID: "UF-SPC-03", Surface: kind.SurfaceCLI, Variant: condition.VariantSteady},
		{ID: "UF-SPC-03", Surface: kind.SurfaceShell, Variant: condition.VariantSteady},
		{ID: "UF-SPC-01", Surface: kind.SurfaceShell, Variant: condition.VariantSteady},
		{ID: "UF-SPC-01", Surface: kind.SurfacePane, Variant: condition.VariantSteady},
		{ID: "UF-SPC-01", Surface: kind.SurfaceShell, Variant: condition.VariantShellRestart},
	}
	tests := []struct {
		name  string
		mode  choice.Mode
		smoke []kind.ID
		want  []int
	}{
		{name: "pull request keeps steady headless and the smoke set", mode: choice.ModePullRequest, smoke: []kind.ID{"UF-SPC-01"}, want: []int{0, 2, 4, 5}},
		{name: "pull request with another smoke set", mode: choice.ModePullRequest, smoke: []kind.ID{"UF-SPC-03"}, want: []int{0, 2, 3}},
		{name: "pull request with an empty smoke set", mode: choice.ModePullRequest, want: []int{0, 2}},
		{name: "nightly keeps everything", mode: choice.ModeNightly, want: []int{0, 1, 2, 3, 4, 5, 6}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, pick(cases, tc.want), choice.Select(cases, tc.mode, tc.smoke))
		})
	}
}

func TestModeDeadline(t *testing.T) {
	require.Equal(t, 12*time.Minute, choice.ModePullRequest.Deadline())
	require.Equal(t, 40*time.Minute, choice.ModeNightly.Deadline())
}
