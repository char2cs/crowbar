package tracking_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func folderDeleted(
	id string,
) event.Fact {
	return event.Fact{Name: event.FolderDeleted, Target: id, Space: spaceID}
}

func TestFolderDeletedReportsDecorationFailure(t *testing.T) {
	r := newRig(t, treeOf())
	r.decorations.deleteErr = errors.New("boom")

	assert.Error(t, r.deliver(t, folderDeleted("wt")))
}

func TestSpaceClosedDropsFileDecorations(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		wantErr bool
	}{
		{name: "closing a Space clears its file decorations"},
		{name: "a failure is reported", err: errors.New("boom"), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, treeOf())
			r.decorations.closeErr = tc.err

			err := r.deliver(t, event.Fact{Name: event.SpaceClosed, Target: spaceID})

			assert.Equal(t, tc.wantErr, err != nil)
			assert.Equal(t, []string{spaceID}, r.decorations.closed)
		})
	}
}

func TestSpaceDeletedTakesWhatExtensionsSetForIt(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		wantErr bool
	}{
		{name: "what was set for the Space is forgotten"},
		{name: "a failure is reported", err: errors.New("boom"), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, treeOf())
			r.decorations.forgetErr = tc.err

			err := r.deliver(t, event.Fact{Name: event.SpaceDeleted, Target: spaceID})

			assert.Equal(t, tc.wantErr, err != nil)
			assert.Equal(t, []string{spaceID}, r.decorations.forgotten)
		})
	}
}

func TestFolderDeletedKillsTheTerminalsOfDeletedThreads(t *testing.T) {
	deleted := domainterminal.FolderSession{ID: "gone", ThreadID: "t-gone"}
	alive := domainterminal.FolderSession{ID: "alive", ThreadID: "t-alive"}
	chatless := domainterminal.FolderSession{ID: "chatless"}
	tests := []struct {
		name       string
		held       []domainterminal.FolderSession
		threadsErr error
		killErr    error
		wantKilled []string
		wantErr    bool
	}{
		{name: "a session of a deleted thread is killed", held: []domainterminal.FolderSession{deleted}, wantKilled: []string{"gone"}},
		{name: "a session of a live thread survives", held: []domainterminal.FolderSession{alive}},
		{name: "a chat-less session survives", held: []domainterminal.FolderSession{chatless}},
		{
			name:       "only the deleted threads' sessions are killed",
			held:       []domainterminal.FolderSession{alive, deleted, chatless},
			wantKilled: []string{"gone"},
		},
		{name: "a session already gone is not an error", held: []domainterminal.FolderSession{deleted}, killErr: workbench.ErrSessionNotFound, wantKilled: []string{"gone"}},
		{name: "a failed kill is reported", held: []domainterminal.FolderSession{deleted}, killErr: errors.New("boom"), wantKilled: []string{"gone"}, wantErr: true},
		{name: "a failed thread lookup spares the session", held: []domainterminal.FolderSession{deleted}, threadsErr: errors.New("boom"), wantErr: true},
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
	r.terminals.held["wt"] = []domainterminal.FolderSession{{ID: "gone", ThreadID: "t1"}}
	threadDeleted := event.Fact{Name: event.ThreadDeleted, Target: "t1", Space: spaceID}

	require.NoError(t, r.deliver(t, threadDeleted))
	require.NoError(t, r.deliver(t, folderDeleted("wt")))
	require.NoError(t, r.deliver(t, folderDeleted("wt")))

	assert.Equal(t, []string{"gone", "gone"}, r.terminals.killed)
}

func TestFolderDeletedSparesAMovedThreadsSession(t *testing.T) {
	r := newRig(t, treeOf())
	r.threads.held["moved"] = agent.Thread{ID: "moved"}
	r.terminals.held["old"] = []domainterminal.FolderSession{{ID: "s1", ThreadID: "moved"}}

	require.NoError(t, r.deliver(t, folderDeleted("old")))

	assert.Empty(t, r.terminals.killed)
}
