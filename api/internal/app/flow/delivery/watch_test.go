package delivery_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/log"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/flow/delivery"
	"github.com/char2cs/crowbar/api/internal/app/flow/delivery/internal/watcher"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	enginebus "github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

func started(
	t *testing.T,
	owners fakeOwners,
	folders ...domainfolder.Folder,
) rig {
	t.Helper()
	r := newRig(t, owners, folders...)
	require.NoError(t, r.flow.Start(t.Context()))
	r.files.watches = nil
	r.files.unwatches = nil
	return r
}

func TestWatchOnFacts(t *testing.T) {
	storedPatterns := []string{"node_modules/", "!/.git/"}
	tests := []struct {
		name       string
		owners     fakeOwners
		fact       event.Fact
		wantWatch  []watchCall
		wantUnwach []string
	}{
		{
			name:      "folder.created starts the watch",
			owners:    fakeOwners{gitOwner: {"*.lock"}},
			fact:      event.Fact{Name: event.FolderCreated, Target: "repo", Space: spaceID},
			wantWatch: []watchCall{{path: "/work/repo", key: "repo", globs: []string{"*.lock"}, patterns: storedPatterns}},
		},
		{
			name:      "folder.changed issues the watch again with the stored patterns",
			owners:    fakeOwners{gitOwner: nil},
			fact:      event.Fact{Name: event.FolderChanged, Target: "repo", Space: spaceID},
			wantWatch: []watchCall{{path: "/work/repo", key: "repo", patterns: storedPatterns}},
		},
		{
			name:       "folder.deleted stops the watch",
			owners:     fakeOwners{gitOwner: nil},
			fact:       event.Fact{Name: event.FolderDeleted, Target: "repo", Space: spaceID},
			wantUnwach: []string{"repo"},
		},
		{
			name:       "extension.changed with the owner off stops its watches",
			owners:     fakeOwners{},
			fact:       event.Fact{Name: event.ExtensionChanged, Target: gitOwner},
			wantUnwach: []string{"repo"},
		},
		{
			name:      "extension.activated watches its folders again",
			owners:    fakeOwners{gitOwner: nil},
			fact:      event.Fact{Name: event.ExtensionActivated, Target: gitOwner},
			wantWatch: []watchCall{{path: "/work/repo", key: "repo", patterns: storedPatterns}},
		},
		{
			name:   "extension.activated of another owner touches nothing",
			owners: fakeOwners{gitOwner: nil},
			fact:   event.Fact{Name: event.ExtensionActivated, Target: "other"},
		},
		{
			name:   "unrelated facts touch nothing",
			owners: fakeOwners{gitOwner: nil},
			fact:   event.Fact{Name: event.ThreadCreated, Target: "t1", Space: spaceID},
		},
		{
			name:   "a fact about another folder touches nothing",
			owners: fakeOwners{gitOwner: nil},
			fact:   event.Fact{Name: event.FolderChanged, Target: "elsewhere", Space: spaceID},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := started(t, tc.owners, owned(t, "repo", gitOwner, "/work/repo"))

			require.NoError(t, r.bus.handler(t.Context(), tc.fact))

			assert.Equal(t, tc.wantWatch, r.files.watches)
			assert.Equal(t, tc.wantUnwach, r.files.unwatches)
		})
	}
}

func TestFolderFactOfAGoneSpaceReadsNothing(t *testing.T) {
	reads := 0
	bus := &fakeBus{}
	files := &fakeFiles{}
	held := fakeFolders{reads: &reads, patterns: map[string][]string{}}
	flow := delivery.New(bus, files, fakeSpaces{ids: []string{spaceID}}, held, fakeOwners{gitOwner: nil})
	require.NoError(t, flow.Start(t.Context()))
	reads = 0

	require.NoError(t, bus.handler(t.Context(), event.Fact{Name: event.FolderChanged, Target: "repo", Space: "gone"}))

	assert.Zero(t, reads)
}

func TestWatchFailuresReachTheBus(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name string
		fact event.Fact
	}{
		{name: "folder fact", fact: event.Fact{Name: event.FolderChanged, Target: "repo", Space: spaceID}},
		{name: "extension fact", fact: event.Fact{Name: event.ExtensionActivated, Target: gitOwner}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := started(t, fakeOwners{gitOwner: nil}, owned(t, "repo", gitOwner, "/work/repo"))
			r.files.err = boom

			err := r.bus.handler(t.Context(), tc.fact)

			require.ErrorIs(t, err, boom)
		})
	}
}

func TestStartReadFailures(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name    string
		spaces  watcher.Spaces
		folders watcher.Folders
	}{
		{name: "spaces cannot be listed", spaces: fakeSpaces{err: boom}, folders: fakeFolders{}},
		{name: "the layout cannot be read", spaces: fakeSpaces{ids: []string{spaceID}}, folders: fakeFolders{err: boom}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			flow := delivery.New(&fakeBus{}, &fakeFiles{}, tc.spaces, tc.folders, fakeOwners{})

			require.ErrorIs(t, flow.Start(t.Context()), boom)
		})
	}
}

func TestWatchOnFolderFactReadsTheSpaceOnce(t *testing.T) {
	var reads int
	files := &fakeFiles{}
	bus := &fakeBus{}
	layout := tree.Load(spaceID, []domainfolder.Folder{owned(t, "repo", gitOwner, "/work/repo")}, map[thread.ID]domainfolder.Placement{})
	held := fakeFolders{trees: map[string]tree.Tree{spaceID: layout}, reads: &reads}
	flow := delivery.New(bus, files, fakeSpaces{ids: []string{spaceID}}, held, fakeOwners{gitOwner: nil})
	require.NoError(t, flow.Start(t.Context()))
	reads = 0

	require.NoError(t, bus.handler(t.Context(), event.Fact{Name: event.FolderChanged, Target: "repo", Space: spaceID}))

	assert.Zero(t, reads)
	assert.Len(t, files.watches, 2)
}

type announcingFiles struct {
	*fakeFiles
	unwatched chan string
}

func (f announcingFiles) Unwatch(
	key string,
) {
	f.unwatched <- key
}

type idleClock struct{}

func (idleClock) After(
	time.Duration,
) <-chan time.Time {
	return nil
}

func (idleClock) Now() time.Time { return time.Time{} }

type noSpaces struct{}

func (noSpaces) Open(
	context.Context,
) (
	[]string,
	error,
) {
	return nil, nil
}

func discardFact(
	context.Context,
	any,
	[]byte,
) error {
	return nil
}

func openBus(
	t *testing.T,
) *enginebus.Bus {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	held, err := log.New(db, db)
	require.NoError(t, err)
	opened := enginebus.New(held, held, noSpaces{}, map[string]port.Source{}, discardFact, idleClock{})
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	return opened
}

func TestACrashSignalThroughTheBusResyncsTheWatchesOfItsOwner(t *testing.T) {
	live := openBus(t)
	owners := fakeOwners{gitOwner: nil}
	files := announcingFiles{fakeFiles: &fakeFiles{}, unwatched: make(chan string, 1)}
	held := fakeFolders{
		trees: map[string]tree.Tree{spaceID: tree.Load(
			spaceID,
			[]domainfolder.Folder{owned(t, "repo", gitOwner, "/work/repo")},
			map[thread.ID]domainfolder.Placement{},
		)},
		patterns: map[string][]string{},
	}
	flow := delivery.New(live, files, fakeSpaces{ids: []string{spaceID}}, held, owners)
	require.NoError(t, flow.Start(t.Context()))
	delete(owners, gitOwner)

	live.Signal(event.Signal{Name: event.ExtensionChanged, Target: gitOwner})

	select {
	case key := <-files.unwatched:
		assert.Equal(t, "repo", key)
	case <-time.After(5 * time.Second):
		t.Fatal("the crash signal did not reach the watches")
	}
}
