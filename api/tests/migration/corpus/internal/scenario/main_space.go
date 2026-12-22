package scenario

import (
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/space"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/history"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
)

func AddMainSpace(
	b *draft.Builder,
) {
	project, home := space.AddProject(b, legacy.Project{Name: "main", AvatarEmoji: "rocket"})
	first := history.AddChat(b, history.ChatSpec{Workspace: home})
	history.AddChat(b, history.ChatSpec{Workspace: home, ParentID: first.ID})
	notes := space.AddSpaceFolder(b, project, home, "Notes", "")
	history.AddChat(b, history.ChatSpec{Workspace: home, ParentID: notes})
	history.AddTerminalThread(b, project, legacy.Repository{}, home)

	alpha, checkout := space.AddRepo(b, space.RepoSpec{
		Project: project,
		Name:    "alpha",
		Label:   "AL",
		Color:   "#4f46e5",
		Emoji:   "star",
	})
	addCheckoutThreads(b, project, alpha, checkout)
	addBranchShapes(b, project, alpha)
	addOrphans(b, project, alpha, checkout)
	addNestedRepos(b, project, home)
	addOutsideRepo(b, project)
}

func addNestedRepos(
	b *draft.Builder,
	project legacy.Project,
	home legacy.Workspace,
) {
	folder := space.AddSpaceFolder(b, project, home, "Repos", "")
	beta, betaCheckout := space.AddRepo(b, space.RepoSpec{
		Project:    project,
		Name:       "beta",
		NodeParent: folder,
		HasIcon:    true,
	})
	history.AddChat(b, history.ChatSpec{Workspace: betaCheckout, ParentID: beta.ID})
	gamma, gammaCheckout := space.AddRepo(b, space.RepoSpec{
		Project: project,
		Name:    "gamma",
		HasIcon: true,
		Label:   "GA",
	})
	history.AddChat(b, history.ChatSpec{Workspace: gammaCheckout, ParentID: gamma.ID})

	doomed, doomedCheckout := space.AddRepo(b, space.RepoSpec{
		Project:  project,
		Name:     "delta",
		Deleting: true,
	})
	history.AddChat(b, history.ChatSpec{Workspace: doomedCheckout, ParentID: doomed.ID})
	space.AddBranch(b, space.Provisioned(project, doomed, "feature/doomed"))
}

func addOutsideRepo(
	b *draft.Builder,
	project legacy.Project,
) {
	outside, checkout := space.AddRepo(b, space.RepoSpec{
		Project: project,
		Name:    "epsilon",
		Path:    filepath.Join(b.Home, "elsewhere", "epsilon"),
	})
	history.AddChat(b, history.ChatSpec{Workspace: checkout, ParentID: outside.ID})
	space.AddBranch(b, space.Provisioned(project, outside, "feature/outside"))
}
