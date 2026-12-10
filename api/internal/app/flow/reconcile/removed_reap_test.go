package reconcile_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func TestFolderDeletedKillsTheTerminalsOfDeletedThreads(t *testing.T) {
	deleted := workbench.FolderSession{ID: "gone", ThreadID: "t-gone"}
	alive := workbench.FolderSession{ID: "alive", ThreadID: "t-alive"}
	chatless := workbench.FolderSession{ID: "chatless"}
	tests := []struct {
		name       string
		held       []workbench.FolderSession
		threadsErr error
		killErr    error
		wantKilled []string
		wantErr    bool
	}{
		{name: "a session of a deleted thread is killed", held: []workbench.FolderSession{deleted}, wantKilled: []string{"gone"}},
		{name: "a session of a live thread survives", held: []workbench.FolderSession{alive}},
		{name: "a chat-less session survives", held: []workbench.FolderSession{chatless}},
		{
			name:       "only the deleted threads' sessions are killed",
			held:       []workbench.FolderSession{alive, deleted, chatless},
			wantKilled: []string{"gone"},
		},
		{name: "a session already gone is not an error", held: []workbench.FolderSession{deleted}, killErr: workbench.ErrSessionNotFound, wantKilled: []string{"gone"}},
		{name: "a failed kill is reported", held: []workbench.FolderSession{deleted}, killErr: errors.New("boom"), wantKilled: []string{"gone"}, wantErr: true},
		{name: "a failed thread lookup spares the session", held: []workbench.FolderSession{deleted}, threadsErr: errors.New("boom"), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, treeOf())
			r.threads.held["t-alive"] = agent.Thread{ID: "t-alive"}
			r.threads.getErr = tc.threadsErr
			r.terminals.held["wt"] = tc.held
			r.terminals.killErr = tc.killErr

			err := r.deliver(t, folderDeleted("wt"))

			assert.Equal(t, tc.wantErr, err != nil)
			assert.Equal(t, tc.wantKilled, r.terminals.killed)
		})
	}
}

func TestFolderDeletedKillsTheSameWhateverTheFactOrder(t *testing.T) {
	r := newRig(t, treeOf())
	r.terminals.held["wt"] = []workbench.FolderSession{{ID: "gone", ThreadID: "t1"}}
	threadDeleted := event.Fact{Name: event.ThreadDeleted, Target: "t1", Space: spaceID}

	require.NoError(t, r.deliver(t, threadDeleted))
	require.NoError(t, r.deliver(t, folderDeleted("wt")))
	require.NoError(t, r.deliver(t, folderDeleted("wt")))

	assert.Equal(t, []string{"gone", "gone"}, r.terminals.killed)
}

func TestFolderDeletedSparesAMovedThreadsSession(t *testing.T) {
	r := newRig(t, treeOf())
	r.threads.held["moved"] = agent.Thread{ID: "moved"}
	r.terminals.held["old"] = []workbench.FolderSession{{ID: "s1", ThreadID: "moved"}}

	require.NoError(t, r.deliver(t, folderDeleted("old")))

	assert.Empty(t, r.terminals.killed)
}
