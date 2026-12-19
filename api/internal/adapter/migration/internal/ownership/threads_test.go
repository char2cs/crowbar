package ownership_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/folderfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestFoldersImpl_MakesTheOwningChatTheThreadAFolderWasMadeFor(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := folderfix.WriteFolders(t, h, folderfix.NewFoldersCorpus(t, h))

	tests := []struct {
		name   string
		id     string
		thread domainthread.ID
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
			assert.Equal(t, tt.thread, written.Folders[tt.id].ForThread())
		})
	}
}

func TestFoldersImpl_MintsAThreadOnlyWhenNoChatQualifies(t *testing.T) {
	first := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name   string
		chats  []chat.Record
		thread domainthread.ID
		minted bool
	}{
		{"nothing to adopt", nil, "owner-w1", true},
		{
			"the oldest candidate is adopted",
			[]chat.Record{
				{ID: "newer", WorkspaceRef: "w1", CreatedAt: first.Add(time.Hour)},
				{ID: "older", WorkspaceRef: "w1", CreatedAt: first},
			},
			"older", false,
		},
		{
			"a chat nested under another of the workspace is not a candidate",
			[]chat.Record{
				{ID: "top", WorkspaceRef: "w1", CreatedAt: first.Add(time.Hour)},
				{ID: "nested", WorkspaceRef: "w1", ParentID: "top", CreatedAt: first},
			},
			"top", false,
		},
		{
			"a chat parented to the workspace itself is not a candidate",
			[]chat.Record{{ID: "child", WorkspaceRef: "w1", ParentID: "w1", CreatedAt: first}},
			"owner-w1", true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			corpus := folderfix.NewFoldersCorpus(t, h)
			corpus.Chats = folderfix.RecordedChats{Records: tt.chats}

			written := folderfix.WriteFolders(t, h, corpus)

			assert.Equal(t, tt.thread, written.Folders["w1"].ForThread())
			_, mintedThread := written.Threads[tt.thread]
			assert.Equal(t, tt.minted, mintedThread)
		})
	}
}

func TestFoldersImpl_PlacesAMintedThreadInItsFolderAtTheFolderPath(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := folderfix.NewFoldersCorpus(t, h)
	written := folderfix.WriteFolders(t, h, corpus)

	assert.Equal(t, folder.Thread{ID: "owner-w2", Space: "p1", Folder: "w2", Cwd: corpus.Missing}, written.Threads["owner-w2"])
	assert.Equal(t, folder.Thread{ID: "owner-dw2", Space: "r2", Folder: "r2", Cwd: "/srv/elsewhere"}, written.Threads["owner-dw2"])
	assert.Empty(t, written.Threads["owner-w7"].Cwd)
}
