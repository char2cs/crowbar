package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestIgnoreOwned_TheOwnerReachesItsFolderByID(t *testing.T) {
	current := ownedFixture(t)
	cmd := command.IconPut{Space: testSpace, Owner: extensionOwner(t, "git"), ID: "repo", Image: []byte("x")}

	require.NoError(t, cmd.Validate(&current))
}

func TestIgnoreOwned_NobodyElseReachesIt(t *testing.T) {
	current := ownedFixture(t)
	tests := []struct {
		name  string
		owner string
		id    string
		want  problem.Code
	}{
		{"other extension", "flow", "repo", problem.Forbidden},
		{"missing", "git", "nope", problem.NotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd := command.IconPut{Space: testSpace, Owner: extensionOwner(t, tc.owner), ID: tc.id, Image: []byte("x")}

			assert.Equal(t, tc.want, problem.CodeOf(cmd.Validate(&current)))
		})
	}
}
