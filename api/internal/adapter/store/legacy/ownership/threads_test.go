package ownership_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/folderfix"
	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	"github.com/char2cs/crowbar/api/internal/testutil"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/ownership"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestThreadsOf(t *testing.T) {
	first := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name   string
		chats  []legacy.ChatRecord
		thread domainthread.ID
		mint   domainthread.ID
	}{
		{name: "nothing to adopt", thread: "owner-w1", mint: "owner-w1"},
		{
			name: "a chat flagged as owner is the folder's thread",
			chats: []legacy.ChatRecord{
				{ID: "older", WorkspaceRef: "w1", CreatedAt: first},
				{ID: "flagged", WorkspaceRef: "w1", IsWorkspaceOwner: true, CreatedAt: first.Add(time.Hour)},
			},
			thread: "flagged",
		},
		{
			name: "a branch chat is adopted over an older plain chat",
			chats: []legacy.ChatRecord{
				{ID: "plain", WorkspaceRef: "w1", Type: "chat", CreatedAt: first},
				{ID: "lead", WorkspaceRef: "w1", Type: legacy.TypeLead, CreatedAt: first.Add(time.Hour)},
			},
			thread: "lead",
		},
		{
			name: "the oldest candidate is adopted",
			chats: []legacy.ChatRecord{
				{ID: "newer", WorkspaceRef: "w1", CreatedAt: first.Add(time.Hour)},
				{ID: "older", WorkspaceRef: "w1", CreatedAt: first},
			},
			thread: "older",
		},
		{
			name: "a chat nested under another of the workspace is not a candidate",
			chats: []legacy.ChatRecord{
				{ID: "top", WorkspaceRef: "w1", CreatedAt: first.Add(time.Hour)},
				{ID: "nested", WorkspaceRef: "w1", ParentID: "top", CreatedAt: first},
			},
			thread: "top",
		},
		{
			name:   "a chat parented to the workspace itself is not a candidate",
			chats:  []legacy.ChatRecord{{ID: "child", WorkspaceRef: "w1", ParentID: "w1", CreatedAt: first}},
			thread: "owner-w1",
			mint:   "owner-w1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			owner, mint := ownership.NewFolderThreads(tt.chats).Of(legacy.Workspace{ID: "w1", RepositoryID: "r1"})

			assert.Equal(t, tt.thread, owner)
			assert.Equal(t, tt.mint, mint)
		})
	}
}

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
		chats  []legacy.ChatRecord
		thread domainthread.ID
		minted bool
	}{
		{"nothing to adopt", nil, "owner-w1", true},
		{
			"the oldest candidate is adopted",
			[]legacy.ChatRecord{
				{ID: "newer", WorkspaceRef: "w1", CreatedAt: first.Add(time.Hour)},
				{ID: "older", WorkspaceRef: "w1", CreatedAt: first},
			},
			"older", false,
		},
		{
			"a chat nested under another of the workspace is not a candidate",
			[]legacy.ChatRecord{
				{ID: "top", WorkspaceRef: "w1", CreatedAt: first.Add(time.Hour)},
				{ID: "nested", WorkspaceRef: "w1", ParentID: "top", CreatedAt: first},
			},
			"top", false,
		},
		{
			"a chat parented to the workspace itself is not a candidate",
			[]legacy.ChatRecord{{ID: "child", WorkspaceRef: "w1", ParentID: "w1", CreatedAt: first}},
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

	assert.Equal(t, intake.Minted{ID: "owner-w2", Space: "p1", Folder: "w2", Cwd: corpus.Missing}, written.Threads["owner-w2"])
	assert.Equal(t, intake.Minted{ID: "owner-dw2", Space: "r2", Folder: "r2", Cwd: "/srv/elsewhere"}, written.Threads["owner-dw2"])
	assert.Empty(t, written.Threads["owner-w7"].Cwd)
}
