package threadplan_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/spacefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/threadfix"
	rowpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/row"
	snapshotpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/step"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/thread"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/threadplan"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestThreadsImpl_CarriesEveryGenericChatField(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := threadfix.WriteThreads(t, h, threadfix.NewThreadsCorpus(t, h))

	assert.Equal(t, threadplan.Record{
		ID:                      "c1",
		Space:                   "p1",
		Title:                   "Main",
		TitleLocked:             true,
		CreatedAt:               time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Cwd:                     "/code/p1/app",
		ProviderID:              "claude",
		Model:                   "m1",
		Effort:                  "high",
		PermissionLevel:         "plan",
		PermissionLevelExplicit: true,
		Surface:                 "chat",
	}, written.Threads["c1"].Record)
	assert.Equal(t, "terminal", written.Threads["c5"].Record.Surface)
}

func TestThreadsImpl_UsesTheWorkspacePathAsTheWorkingDirectory(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := threadfix.NewThreadsCorpus(t, h)
	written := threadfix.WriteThreads(t, h, corpus)

	tests := []struct {
		name string
		id   domainthread.ID
		cwd  string
	}{
		{"a worktree thread runs in the worktree", "c2", filepath.Join(corpus.Live, "w1")},
		{"a worktree whose directory is gone keeps its path", "c12", corpus.Missing},
		{"a placeholder thread runs in the repo root", "c3", "/code/p1/app"},
		{"a main checkout thread runs in the repo root", "c4", "/code/p1/app"},
		{"a worktree of an outside repo keeps its own path", "c10", filepath.Join(corpus.Live, "w10")},
		{"a thread of a workspace without a path has none", "c7", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.cwd, written.Threads[tt.id].Record.Cwd)
		})
	}
}

func TestThreadsImpl_PlacesEachThreadInTheSpaceOfItsFolder(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := threadfix.WriteThreads(t, h, threadfix.NewThreadsCorpus(t, h))

	tests := []struct {
		name  string
		id    domainthread.ID
		space string
	}{
		{"a thread in a project's repo", "c4", "p1"},
		{"a thread at the Space root", "c7", "p1"},
		{"a thread of an outside repo's checkout", "c9", "r2"},
		{"a thread of an outside repo's worktree", "c10", "r2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.space, written.Threads[tt.id].Record.Space)
		})
	}
}

func TestThreadsImpl_SkipsChatsTheTreeNeverShowed(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := threadfix.WriteThreads(t, h, threadfix.NewThreadsCorpus(t, h))

	tests := []struct {
		name string
		id   domainthread.ID
	}{
		{"a chat of a tombstoned workspace", "c8"},
		{"a chat with no place in the tree", "c13"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotContains(t, written.Threads, tt.id)
		})
	}
	assert.Len(t, written.Threads, 11)
}

func TestThreadsImpl_SkipsChatsOfTheUnplacedTree(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := threadfix.NewThreadsCorpus(t, h)
	corpus.Home.Chats = append(corpus.Home.Chats, chat.Chat{ID: "c14", Workspace: "ghost"})
	corpus.Chats.Records = append(corpus.Chats.Records, chat.Record{ID: "c14", WorkspaceRef: "ghost"})

	written := threadfix.WriteThreads(t, h, corpus)

	assert.NotContains(t, written.Threads, domainthread.ID("c14"))
}

type droppingSource struct {
	home snapshotpkg.Home
	drop string
}

func (s droppingSource) Snapshot(
	context.Context,
	home.Home,
) (
	snapshotpkg.Snapshot,
	error,
) {
	snapshot := snapshotpkg.Classify(s.home)
	for i, row := range snapshot.Rows {
		if row.ID == s.drop && row.Class == rowpkg.ClassChat {
			snapshot.Rows[i].Fate = rowpkg.FateDroppedOrphan
		}
	}
	return snapshot, nil
}

func TestThreadsImpl_SkipsAndCountsAChatTheSnapshotDropped(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := threadfix.NewThreadsCorpus(t, h)
	written := threadfix.NewRecordedThreads()
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := migration.Begin(context.Background(), h, setting.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := migration.Impls(migration.ImplArgs{})
	for number := range impls {
		impls[number] = apply.Impl{Apply: spacefix.SkipStep}
	}
	impls[step.Threads] = thread.Impl(droppingSource{home: corpus.Home, drop: "c3"}, corpus.Chats, written)
	require.NoError(t, fixture.RunAll(context.Background(), sess, impls))

	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, setting.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.NotContains(t, written.Threads, domainthread.ID("c3"))
	assert.EqualValues(t, 1, report.Last.Counts["dropped_chats"])
	assert.EqualValues(t, 10, report.Last.Counts["threads"])
}
