package scenario

import (
	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"
	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/history"
	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/space"
	"github.com/char2cs/crowbar/api/tests/migration/legacy"
)

func addBranchShapes(
	b *draft.Builder,
	project legacy.Project,
	repo legacy.Repository,
) {
	plain := space.Provisioned(project, repo, "feature/plain")
	plain.Strategy = legacy.MergeStrategySquash
	plainWS, plainOwner := space.AddBranch(b, plain)
	history.AddChat(b, history.ChatSpec{Workspace: plainWS, ParentID: plainOwner.ID})

	rebase := space.Provisioned(project, repo, "feature/rebase")
	rebase.Strategy = legacy.MergeStrategyRebase
	space.AddBranch(b, rebase)

	fork := space.Provisioned(project, repo, "feature/fork")
	fork.ForkParent = plainWS.ID
	fork.NodeParent = plainWS.ID
	space.AddBranch(b, fork)

	kept := space.Provisioned(project, repo, "feature/kept-inside")
	kept.ForkParent = plainWS.ID
	kept.FiledUnder = space.AddRepoFolder(b, project, repo, "Kept inside", plainOwner.ID)
	space.AddBranch(b, kept)

	addLockShapes(b, project, repo)
	addPlaceholderShapes(b, project, repo)
	addTombstoneShapes(b, project, repo)
}

func addLockShapes(
	b *draft.Builder,
	project legacy.Project,
	repo legacy.Repository,
) {
	locked := space.Provisioned(project, repo, "release/1.0")
	locked.Status = legacy.StatusLocked
	locked.CreatedBranch = false
	space.AddBranch(b, locked)

	keep := true
	pinned := space.Provisioned(project, repo, "release/2.0")
	pinned.LockOverride = &keep
	space.AddBranch(b, pinned)

	release := false
	open := space.Provisioned(project, repo, "release/3.0")
	open.Status = legacy.StatusLocked
	open.LockOverride = &release
	space.AddBranch(b, open)

	gone := space.Provisioned(project, repo, "feature/gone")
	gone.PathMissing = true
	space.AddBranch(b, gone)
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
		space.AddBranch(b, space.WorkspaceSpec{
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
	provisioned := space.Provisioned(project, repo, "feature/purging")
	provisioned.Status = legacy.StatusDeleted
	ws, owner := space.AddBranch(b, provisioned)
	history.AddChat(b, history.ChatSpec{Workspace: ws, ParentID: owner.ID})

	space.AddBranch(b, space.WorkspaceSpec{
		Project:      project,
		Repo:         repo,
		Branch:       "feature/purged",
		Status:       legacy.StatusDeleted,
		Provisioning: legacy.Placeholder,
	})
}
