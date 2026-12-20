package check_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/check"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/tile"
)

func TestStatusLinesUseDevelopsOnboardingStrings(t *testing.T) {
	cases := []struct {
		name  string
		setup func(e *double.Exec)
		want  []check.StatusLine
	}{
		{
			name: "everything ready",
			setup: func(e *double.Exec) {
				e.Ok("git --version", "git version 2.45.1\n")
				e.Ok("gh --version", "")
				e.Ok("gh auth status", "")
				e.Ok("glab --version", "")
				e.Ok("glab auth status", "")
			},
			want: []check.StatusLine{
				{Tone: tile.TonePositive, Text: "2.45.1"},
				{Tone: tile.TonePositive, Text: "Authenticated"},
				{Tone: tile.TonePositive, Text: "Authenticated"},
			},
		},
		{
			name: "git version missing from output",
			setup: func(e *double.Exec) {
				e.Ok("git --version", "")
				e.Missing("gh --version")
				e.Missing("glab --version")
			},
			want: []check.StatusLine{
				{Tone: tile.TonePositive, Text: "Installed"},
				{Tone: tile.ToneWarning, Text: "Not installed — optional, enables GitHub features"},
				{Tone: tile.ToneWarning, Text: "Not installed — optional, enables GitLab features"},
			},
		},
		{
			name: "git missing and clis signed out",
			setup: func(e *double.Exec) {
				e.Missing("git --version")
				e.Ok("gh --version", "")
				e.Exit("gh auth status", "")
				e.Ok("glab --version", "")
				e.Exit("glab auth status", "")
			},
			want: []check.StatusLine{
				{Tone: tile.ToneNegative, Text: "Not found — install from git-scm.com"},
				{Tone: tile.ToneWarning, Text: "Not signed in — run: gh auth login"},
				{Tone: tile.ToneWarning, Text: "Not signed in — run: glab auth login"},
			},
		},
		{
			name: "version probe exiting non zero counts as missing",
			setup: func(e *double.Exec) {
				e.Exit("git --version", "")
				e.Exit("gh --version", "")
				e.Exit("glab --version", "")
			},
			want: []check.StatusLine{
				{Tone: tile.ToneNegative, Text: "Not found — install from git-scm.com"},
				{Tone: tile.ToneWarning, Text: "Not installed — optional, enables GitHub features"},
				{Tone: tile.ToneWarning, Text: "Not installed — optional, enables GitLab features"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			exec := double.NewExec()
			tc.setup(exec)
			sink := &recordedStatus{}
			check.NewChecker(exec, sink).Publish(double.Repo)
			expect.Equal(t, sink.published, [][]check.StatusLine{tc.want})
		})
	}
}
