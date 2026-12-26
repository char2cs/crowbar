package forge_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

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
