package migration

import (
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (b *corpusBuilder) addMainSpace() {
	project, home := b.addProject(domain.Project{Name: "main", AvatarEmoji: "rocket"})
	first := b.addChat(corpusChatSpec{Workspace: home})
	b.addChat(corpusChatSpec{Workspace: home, ParentID: first.ID})
	notes := b.addSpaceFolder(project, home, "Notes", "")
	b.addChat(corpusChatSpec{Workspace: home, ParentID: notes})
	b.addTerminalThread(project, domain.Repository{}, home)

	alpha, checkout := b.addRepo(corpusRepoSpec{
		Project: project,
		Name:    "alpha",
		Label:   "AL",
		Color:   "#4f46e5",
		Emoji:   "star",
	})
	b.addCheckoutThreads(project, alpha, checkout)
	b.addBranchShapes(project, alpha)
	b.addOrphans(project, alpha, checkout)
	b.addNestedRepos(project, home)
	b.addOutsideRepo(project)
}

func (b *corpusBuilder) addNestedRepos(
	project domain.Project,
	home domain.Workspace,
) {
	folder := b.addSpaceFolder(project, home, "Repos", "")
	beta, betaCheckout := b.addRepo(corpusRepoSpec{
		Project:    project,
		Name:       "beta",
		NodeParent: folder,
		HasIcon:    true,
	})
	b.addChat(corpusChatSpec{Workspace: betaCheckout, ParentID: beta.ID})
	gamma, gammaCheckout := b.addRepo(corpusRepoSpec{
		Project: project,
		Name:    "gamma",
		HasIcon: true,
		Label:   "GA",
	})
	b.addChat(corpusChatSpec{Workspace: gammaCheckout, ParentID: gamma.ID})

	doomed, doomedCheckout := b.addRepo(corpusRepoSpec{
		Project:  project,
		Name:     "delta",
		Deleting: true,
	})
	b.addChat(corpusChatSpec{Workspace: doomedCheckout, ParentID: doomed.ID})
	b.addBranch(b.addProvisioned(project, doomed, "feature/doomed"))
}

func (b *corpusBuilder) addOutsideRepo(
	project domain.Project,
) {
	outside, checkout := b.addRepo(corpusRepoSpec{
		Project: project,
		Name:    "epsilon",
		Path:    filepath.Join(b.home, "elsewhere", "epsilon"),
	})
	b.addChat(corpusChatSpec{Workspace: checkout, ParentID: outside.ID})
	b.addBranch(b.addProvisioned(project, outside, "feature/outside"))
}
