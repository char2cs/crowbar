package corpus

import (
	"cmp"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/tree"
)

func addWorkspace(
	b *draft.Builder,
	spec corpusWorkspaceSpec,
) (
	ws legacy.Workspace,
) {
	ws = legacy.Workspace{
		ID:            b.ID("workspace"),
		RepoID:        spec.Repo.ID,
		ProjectID:     spec.Project.ID,
		Branch:        spec.Branch,
		ParentID:      spec.ForkParent,
		Status:        spec.Status,
		MergeStrategy: spec.Strategy,
		HeldByPath:    spec.HeldByPath,
		LockOverride:  spec.LockOverride,
		CreatedBranch: spec.CreatedBranch,
		Provisioning:  spec.Provisioning,
		Kind:          legacy.KindGit,
		CreatedAt:     b.Clock(),
		LastActivity:  b.Clock(),
	}
	if spec.Provisioning == legacy.Provisioned {
		ws.WorktreePath = worktreePath(b, spec, ws.ID)
	}
	b.World.Workspaces = append(b.World.Workspaces, ws)
	parent := cmp.Or(spec.NodeParent, spec.Repo.ID)
	b.TreeFor(spec.Project.ID).Nodes[ws.ID] = tree.Node{
		ID:       ws.ID,
		Kind:     tree.KindWorkspace,
		ParentID: parent,
		Order:    b.Order(parent),
	}
	return ws
}

func worktreePath(
	b *draft.Builder,
	spec corpusWorkspaceSpec,
	workspaceID string,
) string {
	path := filepath.Join(b.Home, "projects", spec.Project.ID, spec.Repo.ID, "branches", workspaceID, "worktree")
	if spec.PathMissing {
		b.World.Absent[workspaceID] = true
		return path
	}
	b.Mkdir(path)
	return path
}
