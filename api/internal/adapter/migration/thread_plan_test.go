package migration_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestThreadsImpl_CarriesEveryGenericChatField(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := writeThreads(t, h, newThreadsCorpus(t, h))

	assert.Equal(t, migration.ThreadRecord{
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
		Surface:                 domain.SurfaceChat,
	}, written.threads["c1"].Record)
	assert.Equal(t, domain.SurfaceTerminal, written.threads["c5"].Record.Surface)
}

func TestThreadsImpl_UsesTheWorkspacePathAsTheWorkingDirectory(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := newThreadsCorpus(t, h)
	written := writeThreads(t, h, corpus)

	tests := []struct {
		name string
		id   domain.ThreadID
		cwd  string
	}{
		{"a worktree thread runs in the worktree", "c2", filepath.Join(corpus.live, "w1")},
		{"a worktree whose directory is gone keeps its path", "c12", corpus.missing},
		{"a placeholder thread runs in the repo root", "c3", "/code/p1/app"},
		{"a main checkout thread runs in the repo root", "c4", "/code/p1/app"},
		{"a worktree of an outside repo keeps its own path", "c10", filepath.Join(corpus.live, "w10")},
		{"a thread of a workspace without a path has none", "c7", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.cwd, written.threads[tt.id].Record.Cwd)
		})
	}
}

func TestThreadsImpl_PlacesEachThreadInTheSpaceOfItsFolder(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := writeThreads(t, h, newThreadsCorpus(t, h))

	tests := []struct {
		name  string
		id    domain.ThreadID
		space string
	}{
		{"a thread in a project's repo", "c4", "p1"},
		{"a thread at the Space root", "c7", "p1"},
		{"a thread of an outside repo's checkout", "c9", "r2"},
		{"a thread of an outside repo's worktree", "c10", "r2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.space, written.threads[tt.id].Record.Space)
		})
	}
}

func TestThreadsImpl_SkipsChatsTheTreeNeverShowed(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := writeThreads(t, h, newThreadsCorpus(t, h))

	tests := []struct {
		name string
		id   domain.ThreadID
	}{
		{"a chat of a tombstoned workspace", "c8"},
		{"a chat with no place in the tree", "c13"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotContains(t, written.threads, tt.id)
		})
	}
	assert.Len(t, written.threads, 11)
}

func TestThreadsImpl_SkipsChatsOfTheUnplacedTree(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := newThreadsCorpus(t, h)
	corpus.home.Chats = append(corpus.home.Chats, migration.LegacyChat{ID: "c14", Workspace: "ghost"})
	corpus.chats.chats = append(corpus.chats.chats, domain.Chat{ID: "c14", WorkspaceID: "ghost"})

	written := writeThreads(t, h, corpus)

	assert.NotContains(t, written.threads, domain.ThreadID("c14"))
}

type droppingSource struct {
	home migration.LegacyHome
	drop string
}

func (s droppingSource) Snapshot(
	context.Context,
	home.Home,
) (
	migration.LegacySnapshot,
	error,
) {
	snapshot := migration.Classify(s.home)
	for i, row := range snapshot.Rows {
		if row.ID == s.drop && row.Class == migration.ClassChat {
			snapshot.Rows[i].Fate = migration.FateDroppedOrphan
		}
	}
	return snapshot, nil
}

func TestThreadsImpl_SkipsAndCountsAChatTheSnapshotDropped(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := newThreadsCorpus(t, h)
	written := newRecordedThreads()
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := migration.Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := migration.Impls(migration.ImplArgs{})
	for number := range impls {
		impls[number] = migrate.Impl{Apply: skipStep}
	}
	impls[migration.StepThreads] = migration.ThreadsImpl(droppingSource{home: corpus.home, drop: "c3"}, corpus.chats, written)
	require.NoError(t, migration.RunAll(context.Background(), sess, impls))

	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, migrate.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.NotContains(t, written.threads, domain.ThreadID("c3"))
	assert.EqualValues(t, 1, report.Last.Counts["dropped_chats"])
	assert.EqualValues(t, 10, report.Last.Counts["threads"])
}
