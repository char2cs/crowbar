package forge_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
)

func TestStatusLinesUseDevelopsOnboardingStrings(t *testing.T) {
	cases := []struct {
		name  string
		setup func(e *scriptedExec)
		want  []forge.StatusLine
	}{
		{
			name: "everything ready",
			setup: func(e *scriptedExec) {
				e.ok("git --version", "git version 2.45.1\n")
				e.ok("gh --version", "")
				e.ok("gh auth status", "")
				e.ok("glab --version", "")
				e.ok("glab auth status", "")
			},
			want: []forge.StatusLine{
				{Tone: forge.TonePositive, Text: "2.45.1"},
				{Tone: forge.TonePositive, Text: "Authenticated"},
				{Tone: forge.TonePositive, Text: "Authenticated"},
			},
		},
		{
			name: "git version missing from output",
			setup: func(e *scriptedExec) {
				e.ok("git --version", "")
				e.missing("gh --version")
				e.missing("glab --version")
			},
			want: []forge.StatusLine{
				{Tone: forge.TonePositive, Text: "Installed"},
				{Tone: forge.ToneWarning, Text: "Not installed — optional, enables GitHub features"},
				{Tone: forge.ToneWarning, Text: "Not installed — optional, enables GitLab features"},
			},
		},
		{
			name: "git missing and clis signed out",
			setup: func(e *scriptedExec) {
				e.missing("git --version")
				e.ok("gh --version", "")
				e.exit("gh auth status", "")
				e.ok("glab --version", "")
				e.exit("glab auth status", "")
			},
			want: []forge.StatusLine{
				{Tone: forge.ToneNegative, Text: "Not found — install from git-scm.com"},
				{Tone: forge.ToneWarning, Text: "Not signed in — run: gh auth login"},
				{Tone: forge.ToneWarning, Text: "Not signed in — run: glab auth login"},
			},
		},
		{
			name: "version probe exiting non zero counts as missing",
			setup: func(e *scriptedExec) {
				e.exit("git --version", "")
				e.exit("gh --version", "")
				e.exit("glab --version", "")
			},
			want: []forge.StatusLine{
				{Tone: forge.ToneNegative, Text: "Not found — install from git-scm.com"},
				{Tone: forge.ToneWarning, Text: "Not installed — optional, enables GitHub features"},
				{Tone: forge.ToneWarning, Text: "Not installed — optional, enables GitLab features"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			exec := newScriptedExec()
			tc.setup(exec)
			sink := &recordedStatus{}
			forge.NewChecker(exec, sink).Publish(repo)
			requireEqual(t, sink.published, [][]forge.StatusLine{tc.want})
		})
	}
}
