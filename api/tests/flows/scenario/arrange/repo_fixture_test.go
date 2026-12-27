package arrange_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestRepoFixtureValidate(t *testing.T) {
	tests := []struct {
		name    string
		repo    arrange.RepoFixture
		wantErr error
	}{
		{name: "two commits with origin", repo: arrange.RepoFixture{Commits: 2, Origin: true}},
		{name: "named", repo: arrange.RepoFixture{Name: "lib"}},
		{name: "bad name", repo: arrange.RepoFixture{Name: "a b"}, wantErr: kind.ErrInvalidName},
		{name: "negative commits", repo: arrange.RepoFixture{Commits: -1}, wantErr: arrange.ErrNegativeCommits},
		{name: "generated tree", repo: arrange.RepoFixture{Commits: 1, Folders: 5, Files: 20}},
		{name: "negative folders", repo: arrange.RepoFixture{Commits: 1, Folders: -1}, wantErr: arrange.ErrNegativeTree},
		{name: "negative files", repo: arrange.RepoFixture{Commits: 1, Files: -1}, wantErr: arrange.ErrNegativeTree},
		{name: "changed files", repo: arrange.RepoFixture{Commits: 1, Folders: 5, Files: 20, Changed: 5}},
		{name: "many lines in each changed file", repo: arrange.RepoFixture{Commits: 1, Folders: 5, Files: 20, Changed: 5, Lines: 50}},
		{name: "negative lines", repo: arrange.RepoFixture{Commits: 1, Folders: 5, Files: 20, Changed: 5, Lines: -1}, wantErr: arrange.ErrNegativeTree},
		{name: "lines without changed files", repo: arrange.RepoFixture{Commits: 1, Lines: 50}, wantErr: arrange.ErrLinesNoChange},
		{name: "negative changed", repo: arrange.RepoFixture{Commits: 1, Changed: -1}, wantErr: arrange.ErrNegativeTree},
		{name: "changed without a tree", repo: arrange.RepoFixture{Commits: 1, Changed: 5}, wantErr: arrange.ErrChangedNoTree},
		{name: "tree without a commit", repo: arrange.RepoFixture{Folders: 5}, wantErr: arrange.ErrTreeNoCommits},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.repo.Validate(), tc.wantErr)
		})
	}
}
