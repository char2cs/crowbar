package kind_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestNamesAreCheckedThroughTheFixtures(t *testing.T) {
	tests := []struct {
		name    string
		fixture arrange.Fixture
		wantErr error
	}{
		{name: "letters digits dash underscore", fixture: arrange.Fixture{Space: "Main_1-b"}},
		{name: "a slash", fixture: arrange.Fixture{Space: "a/b"}, wantErr: kind.ErrInvalidName},
		{name: "a space", fixture: arrange.Fixture{Space: "a b"}, wantErr: kind.ErrInvalidName},
		{name: "a repo name with a dot", fixture: arrange.Fixture{Repo: &arrange.RepoFixture{Name: "a.b"}}, wantErr: kind.ErrInvalidName},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.fixture.Validate(), tc.wantErr)
		})
	}
}
