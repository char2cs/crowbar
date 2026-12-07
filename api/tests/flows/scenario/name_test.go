package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestNamesAreCheckedThroughTheFixtures(t *testing.T) {
	tests := []struct {
		name    string
		fixture scenario.Fixture
		wantErr error
	}{
		{name: "letters digits dash underscore", fixture: scenario.Fixture{Space: "Main_1-b"}},
		{name: "a slash", fixture: scenario.Fixture{Space: "a/b"}, wantErr: scenario.ErrInvalidName},
		{name: "a space", fixture: scenario.Fixture{Space: "a b"}, wantErr: scenario.ErrInvalidName},
		{name: "a repo name with a dot", fixture: scenario.Fixture{Repo: &scenario.RepoFixture{Name: "a.b"}}, wantErr: scenario.ErrInvalidName},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.fixture.Validate(), tc.wantErr)
		})
	}
}
