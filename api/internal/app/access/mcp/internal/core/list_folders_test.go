package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	internalcore "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/chat"
)

func TestListFolders_ReturnsFoldersTheCallerSeesInsteadOfWorkspaces(t *testing.T) {
	r := newCoreRig([]chat.Thread{
		{ID: "self", Title: "Fix Auth Bug"},
		{ID: "above", Title: "Plan"},
		{ID: "thread", Title: ""},
		{ID: "other", Title: "Two\r\nLines\nHere"},
		{ID: "outside", Title: "Not Mine"},
	})

	text, err := r.call("list_folders", `{}`)

	require.NoError(t, err)
	require.Equal(t,
		"* mine\n"+
			"    self  Fix Auth Bug\n"+
			"    above  Plan\n"+
			"    thread  (untitled)\n"+
			"below  Backend\n"+
			"    other  Two Lines Here\n",
		text)
}

func TestListFolders_SubtreeOfTheCallersFolderOnly(t *testing.T) {
	r := newCoreRig(nil)

	text, err := r.call("list_folders", ``)

	require.NoError(t, err)
	require.Equal(t, "* mine\nbelow  Backend\n", text)
	require.NotContains(t, text, "root")
	require.NotContains(t, text, "aside")
}

func TestListFolders_Failures(t *testing.T) {
	tests := []struct {
		name    string
		folders coreFolders
		threads coreThreads
		want    string
	}{
		{name: "folders unreadable", folders: coreFolders{err: errors.New("tree down")}, want: "tree down"},
		{name: "threads unreadable", threads: coreThreads{err: errors.New("list down")}, want: "list down"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newCoreRig(nil)
			core := internalcore.New(r.titles, tc.threads, r.logs, tc.folders, r.metrics)

			_, _, err := core.Call(context.Background(), r.caller, "list_folders", nil)

			require.ErrorContains(t, err, tc.want)
		})
	}
}

func TestRegression_ListFoldersShowsTheChatsAboveAWorktree(t *testing.T) {
	r := newWorktreeRig("git")

	text, err := r.call("list_folders", `{}`)

	require.NoError(t, err)
	require.Equal(t,
		"Chats above this one, nearest first:\n"+
			"    parent  Plan\n"+
			"    grandparent  Goal\n"+
			"* wt\n"+
			"    git  Build\n",
		text)
}
