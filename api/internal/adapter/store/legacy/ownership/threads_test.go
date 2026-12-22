package ownership_test

import (
	"testing"
	"time"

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
