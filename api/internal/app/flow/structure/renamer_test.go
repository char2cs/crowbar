package structure_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const renameAction = "git.rename"

func renameWorld() *moveWorld {
	w := newMoveWorld(
		[]domainfolder.Folder{
			user("plain", ""),
			ownedBy("repo", "", gitOwner, "repo:/r"),
		},
		nil,
	)
	w.extensions.renameAction = renameAction
	return w
}

func TestRename_UserFolderIsRenamedByCore(t *testing.T) {
	w := renameWorld()

	err := structure.NewRenamer(w.repo, w.extensions, w.extensions, w.extensions).Rename(context.Background(), spaceID, "plain", "  Work ")

	require.NoError(t, err)
	assert.Equal(t, []string{"rename:plain"}, w.repo.trace)
	renamed, _ := w.repo.tree.Folder("plain")
	assert.Equal(t, "Work", renamed.Style.Label)
	assert.Empty(t, w.extensions.calls)
}

func TestRename_Refusals(t *testing.T) {
	tests := []struct {
		name     string
		id       string
		label    string
		prepare  func(*moveWorld)
		wantErr  error
		wantCode problem.Code
	}{
		{"owner declares no rename", "repo", "x", func(w *moveWorld) { w.extensions.renameAction = "" }, structure.ErrRenameNotOffered, problem.Conflict},
		{"owner is off", "repo", "x", func(w *moveWorld) { w.extensions.on = ownersOn() }, structure.ErrOwnerOff, problem.Unavailable},
		{"unknown folder", "nope", "x", nil, nil, problem.NotFound},
		{"blank name on a user folder", "plain", "   ", nil, nil, problem.InvalidArgument},
		{"the owner's action fails", "repo", "x", func(w *moveWorld) { w.extensions.actionErr = errBoom }, errBoom, problem.Internal},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := prepared(renameWorld(), tc.prepare)

			err := structure.NewRenamer(w.repo, w.extensions, w.extensions, w.extensions).Rename(context.Background(), spaceID, tc.id, tc.label)

			require.Error(t, err)
			assert.Equal(t, tc.wantCode, problem.CodeOf(err))
			requireIsWhenSet(t, err, tc.wantErr)
			assert.Empty(t, w.repo.trace)
		})
	}
}

func TestRename_TreeErrorSurfaces(t *testing.T) {
	w := renameWorld()
	w.repo.err = errors.New("tree unavailable")

	err := structure.NewRenamer(w.repo, w.extensions, w.extensions, w.extensions).Rename(context.Background(), spaceID, "plain", "x")

	require.ErrorIs(t, err, w.repo.err)
}
