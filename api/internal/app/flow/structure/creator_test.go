package structure_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func created() []string {
	return []string{"create:new"}
}

func createWorld() *moveWorld {
	return newMoveWorld(
		[]domainfolder.Folder{
			user("plain", ""),
			ownedBy("repo", "", gitOwner, "repo:/r"),
			user("inside", "repo"),
		},
		map[thread.ID]domainfolder.Placement{"t1": {Folder: ""}},
	)
}

func TestCreate_NewUserFolder(t *testing.T) {
	tests := []struct {
		name      string
		parent    string
		on        []extension.ID
		wantErr   error
		wantCode  problem.Code
		wantTrace []string
	}{
		{"at Space level", "", []extension.ID{gitOwner}, nil, "", created()},
		{"inside a user folder", "plain", []extension.ID{gitOwner}, nil, "", created()},
		{"inside an owned folder whose owner is on", "repo", []extension.ID{gitOwner}, nil, "", created()},
		{"inside a user folder of an owned folder whose owner is on", "inside", []extension.ID{gitOwner}, nil, "", created()},
		{"inside an owned folder whose owner is off", "repo", nil, structure.ErrOwnerOff, problem.Unavailable, nil},
		{"inside a user folder of an owned folder whose owner is off", "inside", nil, structure.ErrOwnerOff, problem.Unavailable, nil},
		{"under a thread", "t1", []extension.ID{gitOwner}, nil, problem.TreeNotAContainer, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := createWorld()
			w.extensions.on = ownersOn(tc.on...)

			_, err := structure.NewCreator(w.repo, w.extensions).Create(
				context.Background(),
				structure.CreateRequest{Space: spaceID, ID: "new", Parent: tc.parent, Label: "  Group  "},
			)

			expectOutcome(t, err, tc.wantCode, "")
			requireIsWhenSet(t, err, tc.wantErr)
			assert.Equal(t, tc.wantTrace, w.repo.trace)
		})
	}
}

func TestCreate_TheFolderIsTheUsersWithATrimmedLabel(t *testing.T) {
	w := createWorld()

	tree, err := structure.NewCreator(w.repo, w.extensions).Create(
		context.Background(),
		structure.CreateRequest{Space: spaceID, ID: "new", Parent: "plain", Label: "  Group  "},
	)

	require.NoError(t, err)
	made, found := tree.Folder("new")
	require.True(t, found)
	assert.True(t, made.Owner().IsUser())
	assert.Equal(t, "Group", made.Style.Label)
	assert.Equal(t, "plain", made.Parent)
}

func TestCreate_RepositoryErrorSurfaces(t *testing.T) {
	w := createWorld()
	w.repo.err = errBoom

	_, err := structure.NewCreator(w.repo, w.extensions).Create(
		context.Background(),
		structure.CreateRequest{Space: spaceID, ID: "new", Parent: "plain", Label: "Group"},
	)

	require.ErrorIs(t, err, errBoom)
}
