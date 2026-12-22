package migration

import (
	"cmp"
	"path/filepath"
)

func addWorkspace(
	b *corpusBuilder,
	spec corpusWorkspaceSpec,
) (
	ws legacyWorkspace,
) {
	ws = legacyWorkspace{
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
		Kind:          legacyKindGit,
		CreatedAt:     b.clock(),
		LastActivity:  b.clock(),
	}
	if spec.Provisioning == legacyProvisioned {
		ws.WorktreePath = worktreePath(b, spec, ws.ID)
	}
	b.world.workspaces = append(b.world.workspaces, ws)
	parent := cmp.Or(spec.NodeParent, spec.Repo.ID)
	b.treeFor(spec.Project.ID).Nodes[ws.ID] = legacyNode{
		ID:       ws.ID,
		Kind:     legacyNodeKindWorkspace,
		ParentID: parent,
		Order:    b.order(parent),
	}
	return ws
}

func worktreePath(
	b *corpusBuilder,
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
