package migration

import (
	"cmp"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

func (b *corpusBuilder) addWorkspace(
	spec corpusWorkspaceSpec,
) (
	ws domain.Workspace,
) {
	ws = domain.Workspace{
		ID:            b.id("workspace"),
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
		Kind:          domain.WorkspaceKindGit,
		CreatedAt:     b.clock(),
		LastActivity:  b.clock(),
	}
	if spec.Provisioning == domain.WorkspaceProvisioned {
		ws.WorktreePath = b.worktreePath(spec, ws.ID)
	}
	b.world.workspaces = append(b.world.workspaces, ws)
	parent := cmp.Or(spec.NodeParent, spec.Repo.ID)
	b.treeFor(spec.Project.ID).Nodes[ws.ID] = tree.Node{
		ID:       ws.ID,
		Kind:     tree.KindWorkspace,
		ParentID: parent,
		Order:    b.order(parent),
	}
	return ws
}

func (b *corpusBuilder) worktreePath(
	spec corpusWorkspaceSpec,
	workspaceID string,
) string {
	path := filepath.Join(b.home, "projects", spec.Project.ID, spec.Repo.ID, "branches", workspaceID, "worktree")
	if spec.PathMissing {
		b.world.absent[workspaceID] = true
		return path
	}
	b.mkdir(path)
	return path
}
