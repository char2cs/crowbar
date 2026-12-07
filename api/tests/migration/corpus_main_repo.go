package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	gitdomain "github.com/char2cs/crowbar/api/internal/domain/git"
)

func (b *corpusBuilder) addBranchShapes(
	project domain.Project,
	repo domain.Repository,
) {
	plain := b.addProvisioned(project, repo, "feature/plain")
	plain.Strategy = gitdomain.MergeStrategySquash
	plainWS, plainOwner := b.addBranch(plain)
	b.addChat(corpusChatSpec{Workspace: plainWS, ParentID: plainOwner.ID})

	rebase := b.addProvisioned(project, repo, "feature/rebase")
	rebase.Strategy = gitdomain.MergeStrategyRebase
	b.addBranch(rebase)

	fork := b.addProvisioned(project, repo, "feature/fork")
	fork.ForkParent = plainWS.ID
	fork.NodeParent = plainWS.ID
	b.addBranch(fork)

	b.addLockShapes(project, repo)
	b.addPlaceholderShapes(project, repo)
	b.addTombstoneShapes(project, repo)
}

func (b *corpusBuilder) addLockShapes(
	project domain.Project,
	repo domain.Repository,
) {
	locked := b.addProvisioned(project, repo, "release/1.0")
	locked.Status = domain.WorkspaceStatusLocked
	locked.CreatedBranch = false
	b.addBranch(locked)

	keep := true
	pinned := b.addProvisioned(project, repo, "release/2.0")
	pinned.LockOverride = &keep
	b.addBranch(pinned)

	release := false
	open := b.addProvisioned(project, repo, "release/3.0")
	open.Status = domain.WorkspaceStatusLocked
	open.LockOverride = &release
	b.addBranch(open)

	gone := b.addProvisioned(project, repo, "feature/gone")
	gone.PathMissing = true
	b.addBranch(gone)
}

func (b *corpusBuilder) addPlaceholderShapes(
	project domain.Project,
	repo domain.Repository,
) {
	shapes := []struct {
		branch string
		status domain.WorkspaceStatus
		held   string
	}{
		{"main-protected", domain.WorkspaceStatusLocked, repo.Path},
		{"import-fallback", domain.WorkspaceStatusNew, repo.Path},
		{"develop-protected", domain.WorkspaceStatusLocked, ""},
		{"import-failed", domain.WorkspaceStatusNew, ""},
	}
	for _, shape := range shapes {
		b.addBranch(corpusWorkspaceSpec{
			Project:      project,
			Repo:         repo,
			Branch:       shape.branch,
			Status:       shape.status,
			Provisioning: domain.WorkspacePlaceholder,
			HeldByPath:   shape.held,
		})
	}
}

func (b *corpusBuilder) addTombstoneShapes(
	project domain.Project,
	repo domain.Repository,
) {
	provisioned := b.addProvisioned(project, repo, "feature/purging")
	provisioned.Status = domain.WorkspaceStatusDeleted
	ws, owner := b.addBranch(provisioned)
	b.addChat(corpusChatSpec{Workspace: ws, ParentID: owner.ID})

	b.addBranch(corpusWorkspaceSpec{
		Project:      project,
		Repo:         repo,
		Branch:       "feature/purged",
		Status:       domain.WorkspaceStatusDeleted,
		Provisioning: domain.WorkspacePlaceholder,
	})
}
