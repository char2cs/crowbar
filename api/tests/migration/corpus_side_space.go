package migration

func addDeletingSpace(
	b *corpusBuilder,
) {
	project, home := addProject(b, legacyProject{Name: "retiring", Deleting: true})
	addChat(b, corpusChatSpec{Workspace: home})
	repo, checkout := addRepo(b, corpusRepoSpec{Project: project, Name: "legacy"})
	addChat(b, corpusChatSpec{Workspace: checkout, ParentID: repo.ID})
	addBranch(b, addProvisioned(project, repo, "feature/retiring"))
}

func addScratchSpace(
	b *corpusBuilder,
) {
	_, home := addProject(b, legacyProject{Name: "scratch", AvatarHasIcon: true, AvatarVersion: 1})
	addChat(b, corpusChatSpec{Workspace: home})
}

func addUnplaced(
	b *corpusBuilder,
) {
	stray := legacyWorkspace{ID: b.id("workspace"), Provisioning: legacyProvisioned}
	addChat(b, corpusChatSpec{Workspace: stray, Tree: legacyUnplaced})
	dropped := b.id("dropped")
	b.treeFor(legacyUnplaced).Nodes[dropped] = legacyNode{ID: dropped, Kind: legacyNodeKindWorkspace, Order: b.order("")}
}
