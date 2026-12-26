package delivery_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/delivery"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/core/readonce"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

const (
	spaceID  = "s1"
	gitOwner = "git"
)

type watchCall struct {
	path     string
	key      string
	globs    []string
	patterns []string
}

type fakeFiles struct {
	watches   []watchCall
	unwatches []string
	err       error
	failPaths map[string]error
}

func (f *fakeFiles) WatchFolder(
	path string,
	key string,
	ignoreGlobs []string,
	ignorePatterns []string,
) error {
	f.watches = append(f.watches, watchCall{path: path, key: key, globs: ignoreGlobs, patterns: ignorePatterns})
	if err, failing := f.failPaths[path]; failing {
		return err
	}
	return f.err
}

func (f *fakeFiles) watchedPaths() (
	paths []string,
) {
	for _, call := range f.watches {
		paths = append(paths, call.path)
	}
	return paths
}

func (f *fakeFiles) Unwatch(
	key string,
) {
	f.unwatches = append(f.unwatches, key)
}

type fakeSpaces struct {
	ids []string
	err error
}

func (f fakeSpaces) List(
	context.Context,
) (
	held []space.Space,
	err error,
) {
	for _, id := range f.ids {
		held = append(held, space.Space{ID: id})
	}
	return held, f.err
}

type fakeFolders struct {
	trees    map[string]tree.Tree
	patterns map[string][]string
	reads    *int
	err      error
}

func (f fakeFolders) countRead() (
	counted struct{},
	err error,
) {
	*f.reads++
	return struct{}{}, nil
}

func (f fakeFolders) read(
	ctx context.Context,
	spaceID string,
) {
	if f.reads == nil {
		return
	}
	_, _ = readonce.Do(ctx, spaceID, f.countRead)
}

func (f fakeFolders) Tree(
	ctx context.Context,
	spaceID string,
) (
	folder.Snapshot,
	error,
) {
	f.read(ctx, spaceID)
	return folder.Snapshot{Tree: f.trees[spaceID]}, f.err
}

func (f fakeFolders) Folder(
	_ context.Context,
	spaceID string,
	id string,
) (
	domainfolder.Folder,
	bool,
	error,
) {
	held, found := f.trees[spaceID].Folder(id)
	return held, found, f.err
}

func (f fakeFolders) IgnorePatternsOf(
	_ context.Context,
	folderID string,
) (
	[]string,
	error,
) {
	return f.patterns[folderID], f.err
}

func (f fakeFolders) IgnorePatterns(
	ctx context.Context,
	spaceID string,
) (
	map[string][]string,
	error,
) {
	f.read(ctx, spaceID)
	return f.patterns, f.err
}

type fakeOwners map[string][]string

func (f fakeOwners) WatchIgnore(
	owner string,
) (
	globs []string,
	subscribed bool,
) {
	globs, subscribed = f[owner]
	return globs, subscribed
}

type fakeBus struct {
	handler func(ctx context.Context, fact event.Fact) error
	err     error
}

func (f *fakeBus) Follow(
	_ context.Context,
	_ string,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	f.handler = handler
	return f.err
}

type rig struct {
	files *fakeFiles
	bus   *fakeBus
	flow  delivery.Follower
}

func newRig(
	t *testing.T,
	owners fakeOwners,
	folders ...domainfolder.Folder,
) rig {
	t.Helper()
	files := &fakeFiles{}
	bus := &fakeBus{}
	layout := tree.Load(spaceID, folders, map[thread.ID]domainfolder.Placement{})
	held := fakeFolders{
		trees:    map[string]tree.Tree{spaceID: layout},
		patterns: map[string][]string{"repo": {"node_modules/", "!/.git/"}},
	}
	return rig{files: files, bus: bus, flow: delivery.New(bus, files, fakeSpaces{ids: []string{spaceID}}, held, owners)}
}

func owned(
	t *testing.T,
	id string,
	owner string,
	path string,
) domainfolder.Folder {
	t.Helper()
	parsed, err := domainfolder.ParseOwner(owner)
	require.NoError(t, err)
	held, err := domainfolder.New(id, spaceID, parsed, id)
	require.NoError(t, err)
	held.Path = path
	return held
}

func TestDeliveryStart(t *testing.T) {
	detached := owned(t, "repo", gitOwner, "/work/repo")
	detached.Detached = true
	tests := []struct {
		name       string
		owners     fakeOwners
		folders    []domainfolder.Folder
		wantWatch  []watchCall
		wantUnwach []string
	}{
		{
			name:      "watches an owned folder with the owner's globs and pushed patterns",
			owners:    fakeOwners{gitOwner: {"*.lock"}},
			folders:   []domainfolder.Folder{owned(t, "repo", gitOwner, "/work/repo")},
			wantWatch: []watchCall{{path: "/work/repo", key: "repo", globs: []string{"*.lock"}, patterns: []string{"node_modules/", "!/.git/"}}},
		},
		{
			name:       "stops the watch of a folder whose owner does not subscribe",
			owners:     fakeOwners{},
			folders:    []domainfolder.Folder{owned(t, "repo", gitOwner, "/work/repo")},
			wantUnwach: []string{"repo"},
		},
		{
			name:       "stops the watch of a detached folder",
			owners:     fakeOwners{gitOwner: nil},
			folders:    []domainfolder.Folder{detached},
			wantUnwach: []string{"repo"},
		},
		{
			name:       "stops the watch of a folder without a path",
			owners:     fakeOwners{gitOwner: nil},
			folders:    []domainfolder.Folder{owned(t, "repo", gitOwner, "")},
			wantUnwach: []string{"repo"},
		},
		{
			name:    "leaves user folders alone",
			owners:  fakeOwners{gitOwner: nil},
			folders: []domainfolder.Folder{owned(t, "ideas", "user", "/work/ideas")},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, tc.owners, tc.folders...)

			require.NoError(t, r.flow.Start(t.Context()))

			assert.Equal(t, tc.wantWatch, r.files.watches)
			assert.Equal(t, tc.wantUnwach, r.files.unwatches)
			assert.NotNil(t, r.bus.handler)
		})
	}
}

func TestDeliveryStart_Failures(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name  string
		files error
		bus   error
	}{
		{name: "the watch is refused", files: boom},
		{name: "the subscription is refused", bus: boom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, fakeOwners{gitOwner: nil}, owned(t, "repo", gitOwner, "/work/repo"))
			r.files.err = tc.files
			r.bus.err = tc.bus

			err := r.flow.Start(t.Context())

			require.ErrorIs(t, err, boom)
		})
	}
}

func TestDeliveryStart_OneBootWatchFails(t *testing.T) {
	boom := errors.New("missing folder")
	tests := []struct {
		name      string
		folders   []domainfolder.Folder
		wantWatch []string
	}{
		{
			name: "the failing folder first",
			folders: []domainfolder.Folder{
				owned(t, "gone", gitOwner, "/work/gone"),
				owned(t, "repo", gitOwner, "/work/repo"),
			},
			wantWatch: []string{"/work/gone", "/work/repo"},
		},
		{
			name: "the failing folder last",
			folders: []domainfolder.Folder{
				owned(t, "repo", gitOwner, "/work/repo"),
				owned(t, "gone", gitOwner, "/work/gone"),
			},
			wantWatch: []string{"/work/repo", "/work/gone"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, fakeOwners{gitOwner: nil}, tc.folders...)
			r.files.failPaths = map[string]error{"/work/gone": boom}

			err := r.flow.Start(t.Context())

			require.ErrorIs(t, err, boom)
			assert.NotNil(t, r.bus.handler)
			assert.ElementsMatch(t, tc.wantWatch, r.files.watchedPaths())
		})
	}
}

func TestDeliveryStart_RebuildsWatchesWhenFollowReplaysNothing(t *testing.T) {
	r := newRig(t, fakeOwners{gitOwner: {"*.lock"}}, owned(t, "repo", gitOwner, "/work/repo"))

	require.NoError(t, r.flow.Start(t.Context()))

	assert.Equal(t, []string{"/work/repo"}, r.files.watchedPaths())
	assert.Empty(t, r.files.unwatches)
}
