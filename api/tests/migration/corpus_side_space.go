package migration

import (
	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/tree"
)

func addDeletingSpace(
	b *corpusBuilder,
) {
	project, home := addProject(b, legacy.Project{Name: "retiring", Deleting: true})
	addChat(b, corpusChatSpec{Workspace: home})
	repo, checkout := addRepo(b, corpusRepoSpec{Project: project, Name: "legacy"})
	addChat(b, corpusChatSpec{Workspace: checkout, ParentID: repo.ID})
	addBranch(b, addProvisioned(project, repo, "feature/retiring"))
}

func addScratchSpace(
	b *corpusBuilder,
) {
	_, home := addProject(b, legacy.Project{Name: "scratch", AvatarHasIcon: true, AvatarVersion: 1})
	addChat(b, corpusChatSpec{Workspace: home})
}

func addUnplaced(
	b *corpusBuilder,
) {
	stray := legacy.Workspace{ID: b.id("workspace"), Provisioning: legacy.Provisioned}
	addChat(b, corpusChatSpec{Workspace: stray, Tree: tree.Unplaced})
	dropped := b.id("dropped")
	b.treeFor(tree.Unplaced).Nodes[dropped] = tree.Node{ID: dropped, Kind: tree.KindWorkspace, Order: b.order("")}
}
