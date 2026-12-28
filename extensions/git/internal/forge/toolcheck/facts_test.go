package toolcheck_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/toolcheck"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
)

func gitVersion(version string) toolcheck.Fact {
	return toolcheck.Fact{Label: "Git", Value: version, Tone: view.TonePositive}
}

func signedIn(label string) toolcheck.Fact {
	return toolcheck.Fact{Label: label, Value: "Signed in", Tone: view.TonePositive}
}

type factsCase struct {
	name  string
	setup func(e *double.Exec)
	want  []toolcheck.Fact
}

func (tc factsCase) run(t *testing.T) {
	exec := double.NewExec()
	tc.setup(exec)
	sink := &recordedFacts{}
	toolcheck.NewChecker(exec, sink).Publish(double.Repo)
	expect.Equal(t, sink.titles, []string{"Programs"})
	expect.Equal(t, sink.published, [][]toolcheck.Fact{tc.want})
}

func refuse(
	e *double.Exec,
	key string,
	kind problem.ErrorKind,
) {
	e.Errs[key] = problem.Error{Kind: kind}
}

func ready(e *double.Exec) {
	e.Ok("git --version", "git version 2.45.1\n")
	e.Ok("gh --version", "")
	e.Ok("gh auth status", "")
	e.Ok("glab --version", "")
	e.Ok("glab auth status", "")
}

func onlyGit(output string) func(e *double.Exec) {
	return func(e *double.Exec) {
		e.Ok("git --version", output)
		refuse(e, "gh --version", problem.KindRefused)
		refuse(e, "glab --version", problem.KindRefused)
	}
}

func TestFactsNameEveryProgram(t *testing.T) {
	absentHub := toolcheck.Fact{Label: "GitHub CLI", Value: "Not installed", Tone: view.ToneNeutral, Note: "Optional. Adds GitHub features."}
	absentLab := toolcheck.Fact{Label: "GitLab CLI", Value: "Not installed", Tone: view.ToneNeutral, Note: "Optional. Adds GitLab features."}
	noGit := toolcheck.Fact{Label: "Git", Value: "Not found", Tone: view.ToneNegative, Note: "Install it from git-scm.com"}
	cases := []factsCase{
		{name: "everything ready", setup: ready, want: []toolcheck.Fact{gitVersion("2.45.1"), signedIn("GitHub CLI"), signedIn("GitLab CLI")}},
		{name: "a vendor suffix is dropped", setup: onlyGit("git version 2.54.0 (Apple Git-157)\n"), want: []toolcheck.Fact{gitVersion("2.54.0")}},
		{name: "a platform suffix is dropped", setup: onlyGit("git version 2.45.1.windows.1\n"), want: []toolcheck.Fact{gitVersion("2.45.1")}},
		{name: "output without a version", setup: onlyGit("git version unknown\n"), want: []toolcheck.Fact{gitVersion("Installed")}},
		{
			name: "no output and no forge clis",
			setup: func(e *double.Exec) {
				e.Ok("git --version", "")
				e.Missing("gh --version")
				e.Missing("glab --version")
			},
			want: []toolcheck.Fact{gitVersion("Installed"), absentHub, absentLab},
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
			want: []toolcheck.Fact{
				noGit,
				{Label: "GitHub CLI", Value: "Signed out", Tone: view.ToneWarning, Note: "Run gh auth login"},
				{Label: "GitLab CLI", Value: "Signed out", Tone: view.ToneWarning, Note: "Run glab auth login"},
			},
		},
		{
			name: "version probe exiting non zero counts as missing",
			setup: func(e *double.Exec) {
				e.Exit("git --version", "")
				e.Exit("gh --version", "")
				e.Exit("glab --version", "")
			},
			want: []toolcheck.Fact{noGit, absentHub, absentLab},
		},
		{
			name: "a probe awaiting approval has no row",
			setup: func(e *double.Exec) {
				ready(e)
				refuse(e, "git --version", problem.KindNeedsApproval)
				refuse(e, "gh auth status", problem.KindNeedsApproval)
			},
			want: []toolcheck.Fact{signedIn("GitLab CLI")},
		},
		{
			name: "refused probes leave no row",
			setup: func(e *double.Exec) {
				refuse(e, "git --version", problem.KindRefused)
				refuse(e, "gh --version", problem.KindRefused)
				refuse(e, "glab --version", problem.KindRefused)
			},
			want: []toolcheck.Fact{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
