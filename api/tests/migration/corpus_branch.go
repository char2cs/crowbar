package migration

func addBranch(
	b *corpusBuilder,
	spec corpusWorkspaceSpec,
) (
	ws legacyWorkspace,
	owner legacyChatRecord,
) {
	ws = addWorkspace(b, spec)
	owner = addChat(b, corpusChatSpec{
		Workspace:     ws,
		ParentID:      ws.ID,
		Type:          legacyChatTypeBranch,
		OwnsWorkspace: true,
	})
	return ws, owner
}

func addProvisioned(
	project legacyProject,
	repo legacyRepository,
	branch string,
) corpusWorkspaceSpec {
	return corpusWorkspaceSpec{
		Project:       project,
		Repo:          repo,
		Branch:        branch,
		Provisioning:  legacyProvisioned,
		CreatedBranch: true,
	}
}
