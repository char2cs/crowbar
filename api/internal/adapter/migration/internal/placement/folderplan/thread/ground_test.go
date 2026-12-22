package thread_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/thread"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/tests/migration/foldercorpus"
	"github.com/char2cs/crowbar/api/tests/migration/spacecorpus"
	"github.com/char2cs/crowbar/api/tests/migration/threadcorpus"
	"github.com/char2cs/crowbar/api/tests/migration/viewhome"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestThreadsImpl_KeepsEachThreadsFolderParentAndOrder(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := WriteThreads(t, h, threadcorpus.NewThreadsCorpus(t, h))

	tests := []struct {
		name      string
		id        domainthread.ID
		placement folder.Placement
	}{
		{"the main checkout's thread sits in the repo folder", "c1", folder.Placement{Folder: "r1", Order: 0}},
		{"a worktree's owner sits in its folder", "c2", folder.Placement{Folder: "w1", Order: 0}},
		{"a thread nested below another keeps the nesting", "c5", folder.Placement{Folder: "w1", ParentThread: "c2", Order: 1}},
		{"nesting goes as deep as it did", "c6", folder.Placement{Folder: "w1", ParentThread: "c5", Order: 0}},
		{"a placeholder's thread sits in the placeholder's folder", "c3", folder.Placement{Folder: "w3", Order: 2}},
		{"a thread beside a repo's worktrees sits in the repo folder", "c12", folder.Placement{Folder: "r1", Order: 4}},
		{"a thread in a user folder stays in it", "c11", folder.Placement{Folder: "f1", Order: 6}},
		{"a home thread sits at the Space root", "c7", folder.Placement{Order: 3}},
		{"an outside repo's checkout thread sits in the repo folder", "c9", folder.Placement{Folder: "r2", Order: 5}},
		{"an outside repo's worktree thread sits in the worktree folder", "c10", folder.Placement{Folder: "w10", Order: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.placement, written.Threads[tt.id].Placement)
		})
	}
}

func TestThreadsImpl_WritesAThreadAfterTheThreadItIsNestedUnder(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := WriteThreads(t, h, threadcorpus.NewThreadsCorpus(t, h))

	tests := []struct {
		name   string
		parent string
		child  string
	}{
		{"a nested thread follows its parent", "c2", "c5"},
		{"a thread nested twice follows both", "c5", "c6"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Less(t, slices.Index(written.Puts, tt.parent), slices.Index(written.Puts, tt.child))
		})
	}
}

func RunThreads(
	t *testing.T,
	h home.Home,
	legacyFacts snapshot.Home,
	chats foldercorpus.RecordedChats,
	destination thread.Destination,
) error {
	t.Helper()
	return viewhome.RunSteps(t, h, apply.Routines{
		viewhome.ThreadsStep: thread.Impl(spacecorpus.SnapshotSource{Home: legacyFacts}, chats, destination),
	})
}

func WriteThreads(
	t *testing.T,
	h home.Home,
	corpus foldercorpus.FoldersCorpus,
) *threadcorpus.RecordedThreads {
	t.Helper()
	written := threadcorpus.NewRecordedThreads()
	require.NoError(t, RunThreads(t, h, corpus.Home, corpus.Chats, written))
	return written
}
