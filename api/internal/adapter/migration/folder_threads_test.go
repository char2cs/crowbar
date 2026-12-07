package migration_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestFoldersImpl_MakesTheOwningChatTheThreadAFolderWasMadeFor(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := writeFolders(t, h, newFoldersCorpus(t, h))

	tests := []struct {
		name   string
		id     string
		thread domain.ThreadID
	}{
		{"a chat flagged as owner is the folder's thread", "w1", "c2"},
		{"the main checkout's owner is the repo folder's thread", "r1", "c1"},
		{"a branch chat is adopted over an older plain chat", "w3", "c3"},
		{"a workspace with no chat gets a minted thread", "w2", "owner-w2"},
		{"an outside repo takes the minted thread of its checkout", "r2", "owner-dw2"},
		{"a repo with no checkout has no thread", "r3", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.thread, written.folders[tt.id].ForThread())
		})
	}
}

func TestFoldersImpl_MintsAThreadOnlyWhenNoChatQualifies(t *testing.T) {
	first := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name   string
		chats  []domain.Chat
		thread domain.ThreadID
		minted bool
	}{
		{"nothing to adopt", nil, "owner-w1", true},
		{
			"the oldest candidate is adopted",
			[]domain.Chat{
				{ID: "newer", WorkspaceID: "w1", CreatedAt: first.Add(time.Hour)},
				{ID: "older", WorkspaceID: "w1", CreatedAt: first},
			},
			"older", false,
		},
		{
			"a chat nested under another of the workspace is not a candidate",
			[]domain.Chat{
				{ID: "top", WorkspaceID: "w1", CreatedAt: first.Add(time.Hour)},
				{ID: "nested", WorkspaceID: "w1", ParentID: "top", CreatedAt: first},
			},
			"top", false,
		},
		{
			"a chat parented to the workspace itself is not a candidate",
			[]domain.Chat{{ID: "child", WorkspaceID: "w1", ParentID: "w1", CreatedAt: first}},
			"owner-w1", true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			corpus := newFoldersCorpus(t, h)
			corpus.chats = recordedChats{chats: tt.chats}

			written := writeFolders(t, h, corpus)

			assert.Equal(t, tt.thread, written.folders["w1"].ForThread())
			_, mintedThread := written.threads[tt.thread]
			assert.Equal(t, tt.minted, mintedThread)
		})
	}
}

func TestFoldersImpl_PlacesAMintedThreadInItsFolderAtTheFolderPath(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := newFoldersCorpus(t, h)
	written := writeFolders(t, h, corpus)

	assert.Equal(t, migration.FolderThread{ID: "owner-w2", Space: "p1", Folder: "w2", Cwd: corpus.missing}, written.threads["owner-w2"])
	assert.Equal(t, migration.FolderThread{ID: "owner-dw2", Space: "r2", Folder: "r2", Cwd: "/srv/elsewhere"}, written.threads["owner-dw2"])
	assert.Empty(t, written.threads["owner-w7"].Cwd)
}
