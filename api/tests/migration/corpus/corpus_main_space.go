package corpus

import (
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
)

func addMainSpace(
	b *draft.Builder,
) {
	project, home := addProject(b, legacy.Project{Name: "main", AvatarEmoji: "rocket"})
	first := addChat(b, corpusChatSpec{Workspace: home})
	addChat(b, corpusChatSpec{Workspace: home, ParentID: first.ID})
	notes := addSpaceFolder(b, project, home, "Notes", "")
	addChat(b, corpusChatSpec{Workspace: home, ParentID: notes})
	addTerminalThread(b, project, legacy.Repository{}, home)

	alpha, checkout := addRepo(b, corpusRepoSpec{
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
	folder := addSpaceFolder(b, project, home, "Repos", "")
	beta, betaCheckout := addRepo(b, corpusRepoSpec{
		Project:    project,
		Name:       "beta",
		NodeParent: folder,
		HasIcon:    true,
	})
	addChat(b, corpusChatSpec{Workspace: betaCheckout, ParentID: beta.ID})
	gamma, gammaCheckout := addRepo(b, corpusRepoSpec{
		Project: project,
		Name:    "gamma",
		HasIcon: true,
		Label:   "GA",
	})
	addChat(b, corpusChatSpec{Workspace: gammaCheckout, ParentID: gamma.ID})

	doomed, doomedCheckout := addRepo(b, corpusRepoSpec{
		Project:  project,
		Name:     "delta",
		Deleting: true,
	})
	addChat(b, corpusChatSpec{Workspace: doomedCheckout, ParentID: doomed.ID})
	addBranch(b, addProvisioned(project, doomed, "feature/doomed"))
}

func addOutsideRepo(
	b *draft.Builder,
	project legacy.Project,
) {
	outside, checkout := addRepo(b, corpusRepoSpec{
		Project: project,
		Name:    "epsilon",
		Path:    filepath.Join(b.Home, "elsewhere", "epsilon"),
	})
	addChat(b, corpusChatSpec{Workspace: checkout, ParentID: outside.ID})
	addBranch(b, addProvisioned(project, outside, "feature/outside"))
}
