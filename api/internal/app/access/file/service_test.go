package file_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	access "github.com/char2cs/crowbar/api/internal/app/access/file"
	"github.com/char2cs/crowbar/api/internal/app/model/fileview"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
	folderplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

const (
	threadID = "t1"
	spaceID  = "s1"
	owner    = "git"
	folder   = "wt"
	keyOne   = "k1"
	keyTwo   = "k2"
	fileMode = 0o600
	dirMode  = 0o755
)

type nopEmitter struct{}

func (nopEmitter) Signal(
	_ event.Signal,
) {
}

type fakeFolders struct {
	thread  folderplace.Place
	space   folderplace.Place
	row     folderplace.Place
	sources []ignore.Source
	err     error
}

func (f *fakeFolders) Place(
	_ context.Context,
	_ string,
) (
	place folderplace.Place,
	err error,
) {
	return f.thread, f.err
}

func (f *fakeFolders) SpacePlace(
	_ context.Context,
	_ string,
) (
	place folderplace.Place,
	err error,
) {
	return f.space, f.err
}

func (f *fakeFolders) RowPlace(
	_ context.Context,
	_ string,
) (
	place folderplace.Place,
	err error,
) {
	return f.row, f.err
}

func (f *fakeFolders) IgnoreSources(
	_ context.Context,
	_ string,
) (
	sources []ignore.Source,
	err error,
) {
	return f.sources, nil
}

type fakeConstraints struct {
	rules []ignore.Rule
	err   error
}

func (f fakeConstraints) Constraints(
	_ context.Context,
	extension string,
	folderKey string,
) (
	rules []ignore.Rule,
	err error,
) {
	if extension != owner || folderKey != folder {
		return nil, nil
	}
	return f.rules, f.err
}

type issued struct {
	path     string
	key      string
	globs    []string
	patterns []string
}

type fakeWatcher struct {
	calls     []issued
	unwatched []string
	err       error
}

func (w *fakeWatcher) Watch(
	path string,
	key string,
	ignoreGlobs []string,
	ignorePatterns []string,
) error {
	w.calls = append(w.calls, issued{path: path, key: key, globs: ignoreGlobs, patterns: ignorePatterns})
	return w.err
}

func (w *fakeWatcher) Unwatch(
	key string,
) {
	w.unwatched = append(w.unwatched, key)
}

type fakeBus struct {
	handlers map[string]func(ctx context.Context, fact event.Fact) error
	err      error
}

func (b *fakeBus) Subscribe(
	_ context.Context,
	subscriber string,
	_ map[string]int64,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	b.handlers[subscriber] = handler
	return b.err
}

func (b *fakeBus) deliver(
	t *testing.T,
	fact event.Fact,
) {
	t.Helper()
	for _, handler := range b.handlers {
		require.NoError(t, handler(t.Context(), fact))
	}
}

type rig struct {
	engine  *workbench.Engine
	watcher *fakeWatcher
	bus     *fakeBus
}

func newRig(
	t *testing.T,
) rig {
	t.Helper()
	engine := workbench.New(nopEmitter{})
	t.Cleanup(engine.Close)
	bus := &fakeBus{handlers: map[string]func(context.Context, event.Fact) error{}}
	return rig{engine: engine, watcher: &fakeWatcher{}, bus: bus}
}

func (r rig) thread(
	folders *fakeFolders,
	constraints fakeConstraints,
) access.Access {
	return access.New(folders, constraints, r.engine, r.engine, r.engine, r.watcher)
}

func (r rig) space(
	folders *fakeFolders,
	constraints fakeConstraints,
) access.Access {
	return access.NewSpace(folders, constraints, r.engine, r.engine, r.engine, r.watcher)
}

func (r rig) beside(
	folders *fakeFolders,
	constraints fakeConstraints,
) access.Access {
	return access.NewRow(folders, folders, constraints, r.engine, r.engine, r.engine, r.watcher)
}

func seed(
	t *testing.T,
	files ...string,
) string {
	t.Helper()
	root := t.TempDir()
	for _, rel := range files {
		abs := filepath.Join(root, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(abs), dirMode))
		require.NoError(t, os.WriteFile(abs, []byte("x"), fileMode))
	}
	return root
}

func exists(
	path string,
) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestTree_SkipsOnlyTheDefaultExcludeList(
	t *testing.T,
) {
	root := seed(t, "a.txt", ".git/HEAD", "sub/.DS_Store", "sub/b.txt", "ignored/c.txt")
	folders := &fakeFolders{thread: folderplace.Place{Root: root, Space: spaceID}}

	nodes, err := newRig(t).thread(folders, fakeConstraints{}).Tree(context.Background(), threadID, ".")

	require.NoError(t, err)
	var names []string
	for _, n := range nodes {
		names = append(names, n.Name)
	}
	assert.Equal(t, []string{"ignored", "sub", "a.txt"}, names)
}

func TestTree_ResolvesThreadAndSpaceRoutes(
	t *testing.T,
) {
	threadRoot := seed(t, "thread.txt")
	spaceRoot := seed(t, "space.txt")
	folders := &fakeFolders{
		thread: folderplace.Place{Root: threadRoot},
		space:  folderplace.Place{Root: spaceRoot},
		row:    folderplace.Place{Root: seed(t, "row.txt")},
	}
	tests := []struct {
		name string
		open func(rig) access.Access
		want string
	}{
		{"thread route uses the thread's cwd", func(r rig) access.Access { return r.thread(folders, fakeConstraints{}) }, "thread.txt"},
		{"space route uses the space root", func(r rig) access.Access { return r.space(folders, fakeConstraints{}) }, "space.txt"},
		{"row route uses the row's directory", func(r rig) access.Access { return r.beside(folders, fakeConstraints{}) }, "row.txt"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			nodes, err := tc.open(newRig(t)).Tree(context.Background(), "id", ".")

			require.NoError(t, err)
			require.Len(t, nodes, 1)
			assert.Equal(t, tc.want, nodes[0].Name)
			assert.Equal(t, "file", nodes[0].Type)
		})
	}
}

func TestTree_Failures(
	t *testing.T,
) {
	placeErr := errors.New("no thread")
	tests := []struct {
		name    string
		folders *fakeFolders
		dir     string
		wantErr error
	}{
		{"unplaceable thread", &fakeFolders{err: placeErr}, ".", placeErr},
		{"missing directory", &fakeFolders{thread: folderplace.Place{Root: t.TempDir()}}, "nope", os.ErrNotExist},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := newRig(t).thread(tc.folders, fakeConstraints{}).Tree(context.Background(), threadID, tc.dir)

			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

type writeCase struct {
	name string
	do   func(access.Access) error
	done func(root string) bool
}

func writeCases() []writeCase {
	ctx := context.Background()
	return []writeCase{
		{"create file", func(a access.Access) error { return a.CreateFile(ctx, threadID, "new.txt") }, func(r string) bool { return exists(filepath.Join(r, "new.txt")) }},
		{"create dir", func(a access.Access) error { return a.CreateDir(ctx, threadID, "newdir") }, func(r string) bool { return exists(filepath.Join(r, "newdir")) }},
		{"copy", func(a access.Access) error { return a.Copy(ctx, threadID, "a.txt", "copy.txt") }, func(r string) bool { return exists(filepath.Join(r, "copy.txt")) }},
		{"rename", func(a access.Access) error { return a.Rename(ctx, threadID, "a.txt", "b.txt") }, func(r string) bool { return exists(filepath.Join(r, "b.txt")) }},
		{"delete", func(a access.Access) error { return a.Delete(ctx, threadID, "a.txt") }, func(r string) bool { return !exists(filepath.Join(r, "a.txt")) }},
	}
}

func TestWrites(
	t *testing.T,
) {
	denyWrite := ignore.Rule{On: "file-write", Effect: "deny", Reason: "Read-only: this branch is locked"}
	denyMove := ignore.Rule{On: "move", Effect: "deny", Reason: "pinned"}
	owned := folderplace.Place{Space: spaceID, Owner: owner, FolderKey: folder}
	constraintErr := errors.New("store down")
	scenarios := []writeScenario{
		{"unowned thread writes", folderplace.Place{Space: spaceID}, fakeConstraints{rules: []ignore.Rule{denyWrite}}, nil, ""},
		{"owned without rules writes", owned, fakeConstraints{}, nil, ""},
		{"move constraint does not refuse", owned, fakeConstraints{rules: []ignore.Rule{denyMove}}, nil, ""},
		{"file-write deny refuses naming the extension", owned, fakeConstraints{rules: []ignore.Rule{denyMove, denyWrite}}, fileview.ErrRefused, "refused: git: Read-only: this branch is locked"},
		{"constraint lookup failure", owned, fakeConstraints{err: constraintErr}, constraintErr, "store down"},
	}
	for _, sc := range scenarios {
		for _, wc := range writeCases() {
			t.Run(sc.name+"/"+wc.name, sc.runner(wc))
		}
	}
}

type writeScenario struct {
	name        string
	place       folderplace.Place
	constraints fakeConstraints
	wantErr     error
	wantMessage string
}

func (sc writeScenario) runner(
	wc writeCase,
) func(*testing.T) {
	return func(t *testing.T) {
		root := seed(t, "a.txt")
		place := sc.place
		place.Root = root
		acc := newRig(t).thread(&fakeFolders{thread: place}, sc.constraints)

		err := wc.do(acc)

		require.ErrorIs(t, err, sc.wantErr)
		assert.Equal(t, sc.wantErr == nil, wc.done(root))
		if err != nil {
			assert.Contains(t, err.Error(), sc.wantMessage)
		}
	}
}

func TestWrites_EngineFailureIsWrapped(
	t *testing.T,
) {
	root := seed(t, "a.txt")
	acc := newRig(t).thread(&fakeFolders{thread: folderplace.Place{Root: root}}, fakeConstraints{})

	err := acc.CreateFile(context.Background(), threadID, "a.txt")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "file access: create file")
}

func TestWrites_SpaceRouteChecksSpaceRootPlace(
	t *testing.T,
) {
	root := seed(t, "a.txt")
	folders := &fakeFolders{space: folderplace.Place{Root: root, Owner: owner, FolderKey: folder}}
	deny := fakeConstraints{rules: []ignore.Rule{{On: "file-write", Effect: "deny", Reason: "locked"}}}

	err := newRig(t).space(folders, deny).Delete(context.Background(), spaceID, "a.txt")

	require.ErrorIs(t, err, fileview.ErrRefused)
	assert.True(t, exists(filepath.Join(root, "a.txt")))
}

func TestWatch_PassesDefaultExcludeGlobsAndOwnedFolderPatterns(
	t *testing.T,
) {
	root := filepath.Join(t.TempDir(), "space")
	folders := &fakeFolders{
		thread: folderplace.Place{Root: root, Space: spaceID},
		sources: []ignore.Source{
			{Base: filepath.Join(root, "wt"), Lines: []string{"dist"}},
			{Base: filepath.Dir(root), Lines: []string{"above"}},
		},
	}
	r := newRig(t)

	err := r.thread(folders, fakeConstraints{}).Watch(context.Background(), threadID, keyOne)

	require.NoError(t, err)
	want := issued{
		path:     root,
		key:      keyOne,
		globs:    []string{"**/.git", "**/.svn", "**/.hg", "**/CVS", "**/.DS_Store"},
		patterns: []string{"wt/**/dist"},
	}
	assert.Equal(t, []issued{want}, r.watcher.calls)
}

func TestWatch_Failures(
	t *testing.T,
) {
	placeErr := errors.New("no thread")
	watchErr := errors.New("limit")
	tests := []struct {
		name    string
		folders *fakeFolders
		watcher error
		wantErr error
	}{
		{"unplaceable thread", &fakeFolders{err: placeErr}, nil, placeErr},
		{"engine refuses the watch", &fakeFolders{thread: folderplace.Place{Root: "/r"}}, watchErr, watchErr},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)
			r.watcher.err = tc.watcher

			err := r.thread(tc.folders, fakeConstraints{}).Watch(context.Background(), threadID, keyOne)

			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestStart_ReissuesOpenViewsWithNewPatternsOnBothRoutes(
	t *testing.T,
) {
	root := filepath.Join(t.TempDir(), "space")
	folders := &fakeFolders{
		thread: folderplace.Place{Root: root, Space: spaceID},
		space:  folderplace.Place{Root: root, Space: spaceID},
	}
	r := newRig(t)
	threads := r.thread(folders, fakeConstraints{})
	spaces := r.space(folders, fakeConstraints{})
	require.NoError(t, threads.Start(t.Context(), r.bus))
	require.NoError(t, spaces.Start(t.Context(), r.bus))
	require.NoError(t, threads.Watch(t.Context(), threadID, keyOne))
	require.NoError(t, spaces.Watch(t.Context(), spaceID, keyTwo))
	r.watcher.calls = nil
	folders.sources = []ignore.Source{{Base: filepath.Join(root, "wt"), Lines: []string{"dist"}}}

	r.bus.deliver(t, event.Fact{Name: event.FolderChanged, Space: spaceID})

	require.Len(t, r.bus.handlers, 2)
	var keys []string
	for _, call := range r.watcher.calls {
		keys = append(keys, call.key)
		assert.Equal(t, []string{"wt/**/dist"}, call.patterns)
	}
	assert.ElementsMatch(t, []string{keyOne, keyTwo}, keys)
}

func TestStart_SubscribeFailure(
	t *testing.T,
) {
	r := newRig(t)
	r.bus.err = errors.New("bus closed")

	err := r.thread(&fakeFolders{}, fakeConstraints{}).Start(t.Context(), r.bus)

	require.ErrorIs(t, err, r.bus.err)
}
