package toolcheck_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/toolcheck"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
)

func positive(text string) toolcheck.StatusLine {
	return toolcheck.StatusLine{Tone: view.TonePositive, Text: text}
}

func warning(text string) toolcheck.StatusLine {
	return toolcheck.StatusLine{Tone: view.ToneWarning, Text: text}
}

func negative(text string) toolcheck.StatusLine {
	return toolcheck.StatusLine{Tone: view.ToneNegative, Text: text}
}

type linesCase struct {
	name  string
	setup func(e *double.Exec)
	want  []toolcheck.StatusLine
}

func (tc linesCase) run(t *testing.T) {
	exec := double.NewExec()
	tc.setup(exec)
	sink := &recordedStatus{}
	toolcheck.NewChecker(exec, sink).Publish(double.Repo)
	expect.Equal(t, sink.published, [][]toolcheck.StatusLine{tc.want})
}

func refuse(
	e *double.Exec,
	key string,
	kind problem.ErrorKind,
) {
	e.Errs[key] = problem.Error{Kind: kind}
}

func TestStatusLinesUseDevelopsOnboardingStrings(t *testing.T) {
	const (
		noGit  = "Not found — install from git-scm.com"
		noHub  = "Not installed — optional, enables GitHub features"
		noLab  = "Not installed — optional, enables GitLab features"
		ghOut  = "Not signed in — run: gh auth login"
		labOut = "Not signed in — run: glab auth login"
		authed = "Authenticated"
	)
	ready := func(e *double.Exec) {
		e.Ok("git --version", "git version 2.45.1\n")
		e.Ok("gh --version", "")
		e.Ok("gh auth status", "")
		e.Ok("glab --version", "")
		e.Ok("glab auth status", "")
	}
	cases := []linesCase{
		{name: "everything ready", setup: ready, want: []toolcheck.StatusLine{positive("2.45.1"), positive(authed), positive(authed)}},
		{
			name: "git version missing from output",
			setup: func(e *double.Exec) {
				e.Ok("git --version", "")
				e.Missing("gh --version")
				e.Missing("glab --version")
			},
			want: []toolcheck.StatusLine{positive("Installed"), warning(noHub), warning(noLab)},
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
			want: []toolcheck.StatusLine{negative(noGit), warning(ghOut), warning(labOut)},
		},
		{
			name: "version probe exiting non zero counts as missing",
			setup: func(e *double.Exec) {
				e.Exit("git --version", "")
				e.Exit("gh --version", "")
				e.Exit("glab --version", "")
			},
			want: []toolcheck.StatusLine{negative(noGit), warning(noHub), warning(noLab)},
		},
		{
			name: "a probe awaiting approval has no line",
			setup: func(e *double.Exec) {
				ready(e)
				refuse(e, "git --version", problem.KindNeedsApproval)
				refuse(e, "gh auth status", problem.KindNeedsApproval)
			},
			want: []toolcheck.StatusLine{positive(authed)},
		},
		{
			name: "refused probes leave no line",
			setup: func(e *double.Exec) {
				refuse(e, "git --version", problem.KindRefused)
				refuse(e, "gh --version", problem.KindRefused)
				refuse(e, "glab --version", problem.KindRefused)
			},
			want: []toolcheck.StatusLine{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
