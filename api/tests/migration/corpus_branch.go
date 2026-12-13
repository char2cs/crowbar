package migration

func (b *corpusBuilder) addBranch(
	spec corpusWorkspaceSpec,
) (
	ws legacyWorkspace,
	owner legacyChatRecord,
) {
	ws = b.addWorkspace(spec)
	owner = b.addChat(corpusChatSpec{
		Workspace:     ws,
		ParentID:      ws.ID,
		Type:          legacyChatTypeBranch,
		OwnsWorkspace: true,
	})
	return ws, owner
}

func (b *corpusBuilder) addProvisioned(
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
