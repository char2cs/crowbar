package branchreview_test

import (
	"context"
	"errors"
	"io"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecases/mocks"
	"github.com/char2cs/crowbar/api/internal/domain"
	gitdomain "github.com/char2cs/crowbar/api/internal/domain/git"
)

func TestRegression_BranchReviewWithoutARepository_RefusesInsteadOfRunningGit(t *testing.T) {
	ctx := context.Background()
	placeholder := domain.Workspace{
		ID:           "ws-placeholder",
		RepoID:       "r1",
		Branch:       "main",
		Status:       domain.WorkspaceStatusLocked,
		Provisioning: domain.WorkspacePlaceholder,
	}
	home := domain.Workspace{
		ID:           "ws-home",
		Kind:         domain.WorkspaceKindHome,
		WorktreePath: "/projects/p1/home",
		Provisioning: domain.WorkspaceShared,
	}
	wsMock := &mockWorkspace{
		GetFn: func(_ context.Context, id string) (domain.Workspace, error) {
			if id == home.ID {
				return home, nil
			}
			return placeholder, nil
		},
	}
	var mu sync.Mutex
	var gitPaths []string
	record := func(repoPath string) {
		mu.Lock()
		defer mu.Unlock()
		gitPaths = append(gitPaths, repoPath)
	}
	git := &mockGitEngine{
		MergeBaseFn: func(_ context.Context, repoPath, _, _ string) (string, error) {
			record(repoPath)
			return "", errors.New("fatal: Not a valid object name main")
		},
		RevParseFn: func(_ context.Context, repoPath, _ string) (string, error) {
			record(repoPath)
			return "", errors.New("fatal: Not a valid object name main")
		},
	}
	repos := mocks.NewRepositoryStore()
	require.NoError(t, repos.Save(ctx, domain.Repository{ID: "r1", DefaultBranch: "main"}))
	uc := newTestUsecase(wsMock, &mockReviewThread{}, repos, git)

	t.Run("files", func(t *testing.T) {
		_, err := uc.GetFiles(ctx, placeholder.ID, "")
		require.ErrorIs(t, err, domain.ErrNoRepository)
		assert.Contains(t, err.Error(), "main", "the refusal names the branch it is about")
	})
	t.Run("scope", func(t *testing.T) {
		_, err := uc.GetScope(ctx, placeholder)
		require.ErrorIs(t, err, domain.ErrNoRepository)
	})
	t.Run("outline", func(t *testing.T) {
		_, err := uc.GetOutline(ctx, placeholder.ID, "")
		require.ErrorIs(t, err, domain.ErrNoRepository)
	})
	t.Run("patch", func(t *testing.T) {
		_, _, err := uc.GetPatch(ctx, placeholder.ID, "", "f.txt", 0, io.Discard)
		require.ErrorIs(t, err, domain.ErrNoRepository)
	})
	t.Run("search", func(t *testing.T) {
		_, _, err := uc.SearchDiff(ctx, placeholder.ID, "", "needle", gitdomain.SearchOpts{})
		require.ErrorIs(t, err, domain.ErrNoRepository)
	})
	t.Run("a commit-scoped read refuses too", func(t *testing.T) {
		_, err := uc.GetOutline(ctx, placeholder.ID, "abcdef1")
		require.ErrorIs(t, err, domain.ErrNoRepository)
	})
	t.Run("the project home refuses too", func(t *testing.T) {
		_, err := uc.GetFiles(ctx, home.ID, "")
		require.ErrorIs(t, err, domain.ErrNoRepository)
	})

	mu.Lock()
	defer mu.Unlock()
	assert.Empty(t, gitPaths,
		"no review read may reach git with a working directory it does not have, got %v", gitPaths)
}
