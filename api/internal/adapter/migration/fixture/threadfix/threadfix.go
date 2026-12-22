package threadfix

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/folderfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/spacefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/thread"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var ErrThreadRefused = errors.New("destination refused the thread")

func NewRecordedThreads() *recordedThreads {
	return &recordedThreads{Threads: map[domainthread.ID]intake.ThreadWrite{}}
}

func RunThreads(
	t *testing.T,
	h home.Home,
	legacy snapshot.Home,
	chats folderfix.RecordedChats,
	destination thread.Destination,
) error {
	t.Helper()
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := migration.Begin(context.Background(), h, apply.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := migration.Impls(migration.ImplArgs{})
	for number := range impls {
		impls[number] = apply.Routine{Apply: spacefix.SkipStep}
	}
	impls[catalog.Threads] = thread.Impl(spacefix.SnapshotSource{Home: legacy}, chats, destination)
	return fixture.RunAll(context.Background(), sess, impls)
}

func NewThreadsCorpus(
	t *testing.T,
	h home.Home,
) (
	corpus folderfix.FoldersCorpus,
) {
	t.Helper()
	corpus = folderfix.NewFoldersCorpus(t, h)
	first := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	corpus.Home.Chats = []tree.Chat{
		{ID: "c1", Workspace: "dw1", Placement: tree.Placement{ParentID: "dw1", Order: 0}},
		{ID: "c2", Workspace: "w1", Placement: tree.Placement{ParentID: "w1", Order: 0}},
		{ID: "c3", Workspace: "w3", Placement: tree.Placement{ParentID: "w3", Order: 2}},
		{ID: "c4", Workspace: "dw1", Placement: tree.Placement{ParentID: "gone", Order: 8}},
		{ID: "c5", Workspace: "w1", Placement: tree.Placement{ParentID: "c2", Order: 1}},
		{ID: "c6", Workspace: "w1", Placement: tree.Placement{ParentID: "c5", Order: 0}},
		{ID: "c7", Workspace: "home1", Placement: tree.Placement{ParentID: "home1", Order: 3}},
		{ID: "c8", Workspace: "w9", Placement: tree.Placement{ParentID: "w9", Order: 0}},
		{ID: "c9", Workspace: "dw2", Placement: tree.Placement{ParentID: "dw2", Order: 5}},
		{ID: "c10", Workspace: "w10", Placement: tree.Placement{ParentID: "w10", Order: 1}},
		{ID: "c11", Workspace: "dw1", Placement: tree.Placement{ParentID: "f1", Order: 6}},
		{ID: "c12", Workspace: "w2", Placement: tree.Placement{ParentID: "r1", Order: 4}},
	}
	corpus.Chats = folderfix.RecordedChats{Records: []legacy.ChatRecord{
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

func WriteThreads(
	t *testing.T,
	h home.Home,
	corpus folderfix.FoldersCorpus,
) *recordedThreads {
	t.Helper()
	written := NewRecordedThreads()
	require.NoError(t, RunThreads(t, h, corpus.Home, corpus.Chats, written))
	return written
}
