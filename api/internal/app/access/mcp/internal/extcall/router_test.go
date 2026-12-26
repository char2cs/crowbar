package extcall_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/extcall"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/frame"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	extshape "github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type standing struct{ held extcall.Standing }

func (s standing) Standing(
	context.Context,
	extension.ID,
) (
	extcall.Standing,
	error,
) {
	return s.held, nil
}

func TestInstructions(t *testing.T) {
	tools := extcall.New(standing{held: extcall.Standing{Description: "Branches"}}, nil, nil, nil)
	tests := []struct {
		server string
		want   string
	}{
		{server: "crw", want: ""},
		{server: "crw_git", want: "Branches"},
	}
	for _, tc := range tests {
		t.Run(tc.server, func(t *testing.T) {
			got, err := tools.Instructions(t.Context(), tc.server)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestCall_AnExtensionThatIsOffIsRefused(t *testing.T) {
	tools := extcall.New(standing{held: extcall.Standing{Name: "Git"}}, nil, nil, nil)

	_, _, err := tools.Call(t.Context(), frame.Call{Server: "crw_git"}, "branch_out", nil)

	require.EqualError(t, err, "Git is off")
}

type located struct{ found frame.Location }

func (l located) Locate(
	context.Context,
	caller.Verified,
) (
	frame.Location,
	error,
) {
	return l.found, nil
}

type tools struct{ calls []extshape.CallContext }

func (t *tools) Tool(
	_ context.Context,
	_ extension.ID,
	_ string,
	_ string,
	_ string,
	call extshape.CallContext,
) (
	wittypes.ToolResult,
	error,
) {
	t.calls = append(t.calls, call)
	return wittypes.ToolResult{}, nil
}

type identifiers struct{}

func (identifiers) New() string {
	return "trace-1"
}

func locationIn(
	id string,
) frame.Location {
	repo := domainfolder.Restore(
		domainfolder.Folder{ID: "repo", Space: "s", Path: "/r"},
		domainfolder.ExtensionOwner("git"),
		"",
	)
	repo.OwnerKey = "repo-key"
	inside := domainfolder.Restore(domainfolder.Folder{ID: "inside", Space: "s", Parent: "repo"}, domainfolder.UserOwner(), "")
	outside := domainfolder.Restore(domainfolder.Folder{ID: "outside", Space: "s"}, domainfolder.UserOwner(), "")
	layout := tree.Load("s", []domainfolder.Folder{repo, inside, outside}, nil)
	held, _ := layout.Folder(id)
	return frame.Location{Caller: caller.Caller{ThreadID: "t", SpaceID: "s", Folder: held}, Tree: layout}
}

func TestCall_CarriesTheFolderAndWorkingDirectoryOfTheThread(t *testing.T) {
	tests := []struct {
		name   string
		folder string
		key    extshape.FolderKey
		owned  extshape.FolderKey
		cwd    string
	}{
		{name: "an owned folder", folder: "repo", key: "repo-key", owned: "repo-key", cwd: "/r"},
		{name: "a user folder inside it", folder: "inside", owned: "repo-key", cwd: "/r"},
		{name: "a user folder outside any", folder: "outside"},
		{name: "space level", folder: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ran := &tools{}
			on := standing{held: extcall.Standing{Enabled: true, Granted: true}}
			router := extcall.New(on, ran, identifiers{}, located{found: locationIn(tc.folder)})

			_, _, err := router.Call(t.Context(), frame.Call{Server: "crw_git"}, "branch_out", nil)

			require.NoError(t, err)
			require.Len(t, ran.calls, 1)
			assert.Equal(t, tc.folder, ran.calls[0].FolderID)
			assert.Equal(t, tc.key, ran.calls[0].FolderKey)
			assert.Equal(t, tc.owned, ran.calls[0].OwnedFolder)
			assert.Equal(t, tc.cwd, ran.calls[0].Cwd)
		})
	}
}
