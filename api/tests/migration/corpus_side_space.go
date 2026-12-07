package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

func (b *corpusBuilder) addDeletingSpace() {
	project, home := b.addProject(domain.Project{Name: "retiring", Deleting: true})
	b.addChat(corpusChatSpec{Workspace: home})
	repo, checkout := b.addRepo(corpusRepoSpec{Project: project, Name: "legacy"})
	b.addChat(corpusChatSpec{Workspace: checkout, ParentID: repo.ID})
	b.addBranch(b.addProvisioned(project, repo, "feature/retiring"))
}

func (b *corpusBuilder) addScratchSpace() {
	_, home := b.addProject(domain.Project{Name: "scratch", AvatarHasIcon: true, AvatarVersion: 1})
	b.addChat(corpusChatSpec{Workspace: home})
}

func (b *corpusBuilder) addUnplaced() {
	stray := domain.Workspace{ID: b.id("workspace"), Provisioning: domain.WorkspaceProvisioned}
	b.addChat(corpusChatSpec{Workspace: stray, Tree: tree.Unplaced})
	dropped := b.id("dropped")
	b.treeFor(tree.Unplaced).Nodes[dropped] = tree.Node{ID: dropped, Kind: tree.KindWorkspace, Order: b.order("")}
}
