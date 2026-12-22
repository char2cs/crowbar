package migration

func addBranchShapes(
	b *corpusBuilder,
	project legacyProject,
	repo legacyRepository,
) {
	plain := addProvisioned(project, repo, "feature/plain")
	plain.Strategy = legacyMergeStrategySquash
	plainWS, plainOwner := addBranch(b, plain)
	addChat(b, corpusChatSpec{Workspace: plainWS, ParentID: plainOwner.ID})

	rebase := addProvisioned(project, repo, "feature/rebase")
	rebase.Strategy = legacyMergeStrategyRebase
	addBranch(b, rebase)

	fork := addProvisioned(project, repo, "feature/fork")
	fork.ForkParent = plainWS.ID
	fork.NodeParent = plainWS.ID
	addBranch(b, fork)

	addLockShapes(b, project, repo)
	addPlaceholderShapes(b, project, repo)
	addTombstoneShapes(b, project, repo)
}

func addLockShapes(
	b *corpusBuilder,
	project legacyProject,
	repo legacyRepository,
) {
	locked := addProvisioned(project, repo, "release/1.0")
	locked.Status = legacyStatusLocked
	locked.CreatedBranch = false
	addBranch(b, locked)

	keep := true
	pinned := addProvisioned(project, repo, "release/2.0")
	pinned.LockOverride = &keep
	addBranch(b, pinned)

	release := false
	open := addProvisioned(project, repo, "release/3.0")
	open.Status = legacyStatusLocked
	open.LockOverride = &release
	addBranch(b, open)

	gone := addProvisioned(project, repo, "feature/gone")
	gone.PathMissing = true
	addBranch(b, gone)
}

func addPlaceholderShapes(
	b *corpusBuilder,
	project legacyProject,
	repo legacyRepository,
) {
	shapes := []struct {
		branch string
		status string
		held   string
	}{
		{"main-protected", legacyStatusLocked, repo.Path},
		{"import-fallback", legacyStatusNew, repo.Path},
		{"develop-protected", legacyStatusLocked, ""},
		{"import-failed", legacyStatusNew, ""},
	}
	for _, shape := range shapes {
		addBranch(b, corpusWorkspaceSpec{
			Project:      project,
			Repo:         repo,
			Branch:       shape.branch,
			Status:       shape.status,
			Provisioning: legacyPlaceholder,
			HeldByPath:   shape.held,
		})
	}
}

func addTombstoneShapes(
	b *corpusBuilder,
	project legacyProject,
	repo legacyRepository,
) {
	provisioned := addProvisioned(project, repo, "feature/purging")
	provisioned.Status = legacyStatusDeleted
	ws, owner := addBranch(b, provisioned)
	addChat(b, corpusChatSpec{Workspace: ws, ParentID: owner.ID})

	addBranch(b, corpusWorkspaceSpec{
		Project:      project,
		Repo:         repo,
		Branch:       "feature/purged",
		Status:       legacyStatusDeleted,
		Provisioning: legacyPlaceholder,
	})
}
