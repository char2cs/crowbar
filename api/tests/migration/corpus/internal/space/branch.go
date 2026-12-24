package space

import (
	"cmp"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"
	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/history"
	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/thread"
)

func AddBranch(
	b *draft.Builder,
	spec WorkspaceSpec,
) (
	ws legacy.Workspace,
	owner thread.ChatRecord,
) {
	ws = addWorkspace(b, spec)
	owner = history.AddChat(b, history.ChatSpec{
		Workspace:     ws,
		ParentID:      cmp.Or(spec.FiledUnder, ws.ID),
		Type:          thread.ChatTypeBranch,
		OwnsWorkspace: true,
	})
	return ws, owner
}

func Provisioned(
	project legacy.Project,
	repo legacy.Repository,
	branch string,
) WorkspaceSpec {
	return WorkspaceSpec{
		Project:       project,
		Repo:          repo,
		Branch:        branch,
		Provisioning:  legacy.Provisioned,
		CreatedBranch: true,
	}
}
