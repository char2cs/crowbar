package mcp_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestListFolders_ReturnsFoldersTheCallerSeesInsteadOfWorkspaces(t *testing.T) {
	r := newCoreRig([]agent.Thread{
		{ID: "self", Title: "Fix Auth Bug"},
		{ID: "thread", Title: ""},
		{ID: "other", Title: "Two\r\nLines\nHere"},
		{ID: "outside", Title: "Not Mine"},
	})

	text, err := r.call("list_folders", `{}`)

	require.NoError(t, err)
	require.Equal(t,
		"* mine\n"+
			"    self  Fix Auth Bug\n"+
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
			core := mcp.NewCore(r.titles, tc.threads, r.logs, tc.folders, r.metrics)

			_, _, err := core.Call(context.Background(), r.caller, "list_folders", nil)

			require.ErrorContains(t, err, tc.want)
		})
	}
}
