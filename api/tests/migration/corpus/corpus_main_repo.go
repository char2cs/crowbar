package corpus

import (
	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/history"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
)

func addBranchShapes(
	b *draft.Builder,
	project legacy.Project,
	repo legacy.Repository,
) {
	plain := addProvisioned(project, repo, "feature/plain")
	plain.Strategy = legacy.MergeStrategySquash
	plainWS, plainOwner := addBranch(b, plain)
	history.AddChat(b, history.ChatSpec{Workspace: plainWS, ParentID: plainOwner.ID})

	rebase := addProvisioned(project, repo, "feature/rebase")
	rebase.Strategy = legacy.MergeStrategyRebase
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
	b *draft.Builder,
	project legacy.Project,
	repo legacy.Repository,
) {
	locked := addProvisioned(project, repo, "release/1.0")
	locked.Status = legacy.StatusLocked
	locked.CreatedBranch = false
	addBranch(b, locked)

	keep := true
	pinned := addProvisioned(project, repo, "release/2.0")
	pinned.LockOverride = &keep
	addBranch(b, pinned)

	release := false
	open := addProvisioned(project, repo, "release/3.0")
	open.Status = legacy.StatusLocked
	open.LockOverride = &release
	addBranch(b, open)

	gone := addProvisioned(project, repo, "feature/gone")
	gone.PathMissing = true
	addBranch(b, gone)
}

func addPlaceholderShapes(
	b *draft.Builder,
	project legacy.Project,
	repo legacy.Repository,
) {
	shapes := []struct {
		branch string
		status string
		held   string
	}{
		{"main-protected", legacy.StatusLocked, repo.Path},
		{"import-fallback", legacy.StatusNew, repo.Path},
		{"develop-protected", legacy.StatusLocked, ""},
		{"import-failed", legacy.StatusNew, ""},
	}
	for _, shape := range shapes {
		addBranch(b, corpusWorkspaceSpec{
			Project:      project,
			Repo:         repo,
			Branch:       shape.branch,
			Status:       shape.status,
			Provisioning: legacy.Placeholder,
			HeldByPath:   shape.held,
		})
	}
}

func addTombstoneShapes(
	b *draft.Builder,
	project legacy.Project,
	repo legacy.Repository,
) {
	provisioned := addProvisioned(project, repo, "feature/purging")
	provisioned.Status = legacy.StatusDeleted
	ws, owner := addBranch(b, provisioned)
	history.AddChat(b, history.ChatSpec{Workspace: ws, ParentID: owner.ID})

	addBranch(b, corpusWorkspaceSpec{
		Project:      project,
		Repo:         repo,
		Branch:       "feature/purged",
		Status:       legacy.StatusDeleted,
		Provisioning: legacy.Placeholder,
	})
}
