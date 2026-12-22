package threadcorpus

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/tests/migration/foldercorpus"
)

const (
	order2 = 2
	order3 = 3
	order4 = 4
	order5 = 5
	order6 = 6
	order8 = 8
)

func NewThreadsCorpus(
	t *testing.T,
	h home.Home,
) (
	corpus foldercorpus.FoldersCorpus,
) {
	t.Helper()
	corpus = foldercorpus.NewFoldersCorpus(t, h)
	first := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	corpus.Home.Chats = []tree.Chat{
		{ID: "c1", Workspace: "dw1", Placement: tree.Placement{ParentID: "dw1", Order: 0}},
		{ID: "c2", Workspace: "w1", Placement: tree.Placement{ParentID: "w1", Order: 0}},
		{ID: "c3", Workspace: "w3", Placement: tree.Placement{ParentID: "w3", Order: order2}},
		{ID: "c4", Workspace: "dw1", Placement: tree.Placement{ParentID: "gone", Order: order8}},
		{ID: "c5", Workspace: "w1", Placement: tree.Placement{ParentID: "c2", Order: 1}},
		{ID: "c6", Workspace: "w1", Placement: tree.Placement{ParentID: "c5", Order: 0}},
		{ID: "c7", Workspace: "home1", Placement: tree.Placement{ParentID: "home1", Order: order3}},
		{ID: "c8", Workspace: "w9", Placement: tree.Placement{ParentID: "w9", Order: 0}},
		{ID: "c9", Workspace: "dw2", Placement: tree.Placement{ParentID: "dw2", Order: order5}},
		{ID: "c10", Workspace: "w10", Placement: tree.Placement{ParentID: "w10", Order: 1}},
		{ID: "c11", Workspace: "dw1", Placement: tree.Placement{ParentID: "f1", Order: order6}},
		{ID: "c12", Workspace: "w2", Placement: tree.Placement{ParentID: "r1", Order: order4}},
	}
	corpus.Chats = foldercorpus.RecordedChats{Records: []legacy.ChatRecord{
		{ID: "c1", WorkspaceRef: "dw1", IsWorkspaceOwner: true, Title: "Main", TitleLocked: true, CreatedAt: first, Model: "m1", Effort: "high", PermissionLevel: "plan", PermissionLevelExplicit: true, Surface: "chat", ProviderID: "claude", Type: legacy.TypeLead, RepositoryID: "r1"},
		{ID: "c2", WorkspaceRef: "w1", IsWorkspaceOwner: true, CreatedAt: first},
		{ID: "c3", WorkspaceRef: "w3", CreatedAt: first},
		{ID: "c4", WorkspaceRef: "dw1", CreatedAt: first},
		{ID: "c5", WorkspaceRef: "w1", CreatedAt: first, Surface: "terminal"},
		{ID: "c6", WorkspaceRef: "w1", CreatedAt: first},
		{ID: "c7", WorkspaceRef: "home1", CreatedAt: first},
		{ID: "c8", WorkspaceRef: "w9", CreatedAt: first},
		{ID: "c9", WorkspaceRef: "dw2", CreatedAt: first},
		{ID: "c10", WorkspaceRef: "w10", CreatedAt: first},
		{ID: "c11", WorkspaceRef: "dw1", CreatedAt: first},
		{ID: "c12", WorkspaceRef: "w2", CreatedAt: first},
		{ID: "c13", WorkspaceRef: "dw1", CreatedAt: first},
	}}
	return corpus
}
