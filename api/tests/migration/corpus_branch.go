package migration

import "github.com/char2cs/crowbar/api/internal/domain"

func (b *corpusBuilder) addBranch(
	spec corpusWorkspaceSpec,
) (
	ws domain.Workspace,
	owner domain.Chat,
) {
	ws = b.addWorkspace(spec)
	owner = b.addChat(corpusChatSpec{
		Workspace:     ws,
		ParentID:      ws.ID,
		Type:          domain.ChatTypeBranch,
		OwnsWorkspace: true,
	})
	return ws, owner
}

func (b *corpusBuilder) addProvisioned(
	project domain.Project,
	repo domain.Repository,
	branch string,
) corpusWorkspaceSpec {
	return corpusWorkspaceSpec{
		Project:       project,
		Repo:          repo,
		Branch:        branch,
		Provisioning:  domain.WorkspaceProvisioned,
		CreatedBranch: true,
	}
}
