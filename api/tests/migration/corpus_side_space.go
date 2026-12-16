package migration

func (b *corpusBuilder) addDeletingSpace() {
	project, home := b.addProject(legacyProject{Name: "retiring", Deleting: true})
	b.addChat(corpusChatSpec{Workspace: home})
	repo, checkout := b.addRepo(corpusRepoSpec{Project: project, Name: "legacy"})
	b.addChat(corpusChatSpec{Workspace: checkout, ParentID: repo.ID})
	b.addBranch(b.addProvisioned(project, repo, "feature/retiring"))
}

func (b *corpusBuilder) addScratchSpace() {
	_, home := b.addProject(legacyProject{Name: "scratch", AvatarHasIcon: true, AvatarVersion: 1})
	b.addChat(corpusChatSpec{Workspace: home})
}

func (b *corpusBuilder) addUnplaced() {
	stray := legacyWorkspace{ID: b.id("workspace"), Provisioning: legacyProvisioned}
	b.addChat(corpusChatSpec{Workspace: stray, Tree: legacyUnplaced})
	dropped := b.id("dropped")
	b.treeFor(legacyUnplaced).Nodes[dropped] = legacyNode{ID: dropped, Kind: legacyNodeKindWorkspace, Order: b.order("")}
}
