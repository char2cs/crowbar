package frame_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/frame"
	repofolder "github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type folders struct{ layout tree.Tree }

func (f folders) Tree(
	context.Context,
	string,
) (
	repofolder.Snapshot,
	error,
) {
	return repofolder.Snapshot{Tree: f.layout}, nil
}

type spaces struct{}

func (spaces) Get(
	context.Context,
	string,
) (
	space.Space,
	error,
) {
	return space.Space{Root: "/one"}, nil
}

func TestLocate(t *testing.T) {
	held := folder.Restore(folder.Folder{ID: "wt", Space: "s"}, folder.UserOwner(), "")
	layout := tree.Load("s", []folder.Folder{held}, map[thread.ID]folder.Placement{"placed": {Folder: "wt"}})
	locator := frame.NewLocator(folders{layout: layout}, spaces{})

	found, err := locator.Locate(t.Context(), caller.Verified{ThreadID: "placed", SpaceID: "s"})

	require.NoError(t, err)
	assert.Equal(t, "wt", found.Caller.Folder.ID)
	assert.Equal(t, "/one", found.SpaceRoot)

	_, err = locator.Locate(t.Context(), caller.Verified{ThreadID: "ghost", SpaceID: "s"})

	require.ErrorIs(t, err, problem.ErrNotFound)
}
