package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestFixtureValidate(t *testing.T) {
	tests := []struct {
		name    string
		fixture scenario.Fixture
		wantErr error
	}{
		{name: "space", fixture: scenario.Fixture{Space: "main"}},
		{name: "repo", fixture: scenario.Fixture{Repo: &scenario.RepoFixture{Commits: 2}}},
		{name: "provider", fixture: scenario.Fixture{Provider: "claude.yaml"}},
		{name: "extension", fixture: scenario.Fixture{Extension: "sample.crowbar-ext"}},
		{name: "empty", fixture: scenario.Fixture{}, wantErr: scenario.ErrMemberCount},
		{name: "two kinds", fixture: scenario.Fixture{Space: "main", Provider: "x"}, wantErr: scenario.ErrMemberCount},
		{name: "invalid repo", fixture: scenario.Fixture{Repo: &scenario.RepoFixture{Commits: -1}}, wantErr: scenario.ErrNegativeCommits},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.fixture.Validate(), tc.wantErr)
		})
	}
}
