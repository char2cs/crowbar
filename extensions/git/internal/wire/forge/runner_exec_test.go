package forge_test

import (
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/check"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/tile"
	wireforge "github.com/char2cs/crowbar/extensions/git/internal/wire/forge"
)

type recordedStatus struct {
	published [][]check.StatusLine
}

func (s *recordedStatus) Status(lines []check.StatusLine) {
	s.published = append(s.published, lines)
}

func TestCheckerRunsEachToolUnderItsTemplateWithAShortDeadline(t *testing.T) {
	runner := newScriptedRunner()
	runner.ok("git --version", "git version 2.45.1\n")
	runner.ok("gh --version", "")
	runner.exit("gh auth status")
	runner.failures["glab --version"] = errors.New("not found")
	sink := &recordedStatus{}
	wireforge.NewChecker(runner, sink).Publish(repo)
	var templates []string
	for _, req := range runner.requests {
		templates = append(templates, keyOf(req))
		requireEqual(t, req.Timeout, 5*time.Second)
		requireEqual(t, req.Cwd, repo)
	}
	requireEqual(t, templates, []string{"git --version", "gh --version", "gh auth status", "glab --version"})
	requireEqual(t, sink.published, [][]check.StatusLine{{
		{Tone: tile.TonePositive, Text: "2.45.1"},
		{Tone: tile.ToneWarning, Text: "Not signed in — run: gh auth login"},
		{Tone: tile.ToneWarning, Text: "Not installed — optional, enables GitLab features"},
	}})
}

func TestForgeCallsUseTheCLITemplates(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	r.forge.BranchImport().ProtectedBranches(repo)
	var templates []string
	for _, req := range r.requests {
		templates = append(templates, req.Template)
		requireEqual(t, req.Cwd, repo)
	}
	requireEqual(t, templates, []string{cli.TemplateGit, cli.TemplateGh, cli.TemplateGh})
}
