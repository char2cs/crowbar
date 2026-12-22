package corpus

import (
	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/thread"
)

func addBranch(
	b *draft.Builder,
	spec corpusWorkspaceSpec,
) (
	ws legacy.Workspace,
	owner thread.ChatRecord,
) {
	ws = addWorkspace(b, spec)
	owner = addChat(b, corpusChatSpec{
		Workspace:     ws,
		ParentID:      ws.ID,
		Type:          thread.ChatTypeBranch,
		OwnsWorkspace: true,
	})
	return ws, owner
}

func addProvisioned(
	project legacy.Project,
	repo legacy.Repository,
	branch string,
) corpusWorkspaceSpec {
	return corpusWorkspaceSpec{
		Project:       project,
		Repo:          repo,
		Branch:        branch,
		Provisioning:  legacy.Provisioned,
		CreatedBranch: true,
	}
}
