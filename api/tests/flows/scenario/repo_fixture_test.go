package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestRepoFixtureValidate(t *testing.T) {
	tests := []struct {
		name    string
		repo    scenario.RepoFixture
		wantErr error
	}{
		{name: "two commits with origin", repo: scenario.RepoFixture{Commits: 2, Origin: true}},
		{name: "named", repo: scenario.RepoFixture{Name: "lib"}},
		{name: "bad name", repo: scenario.RepoFixture{Name: "a b"}, wantErr: scenario.ErrInvalidName},
		{name: "negative commits", repo: scenario.RepoFixture{Commits: -1}, wantErr: scenario.ErrNegativeCommits},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.repo.Validate(), tc.wantErr)
		})
	}
}
