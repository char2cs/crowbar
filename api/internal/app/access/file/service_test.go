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
	thread  access.Place
	space   access.Place
	sources []access.Source
	err     error
}

func (f *fakeFolders) Place(
	_ context.Context,
	_ string,
) (
	place access.Place,
	err error,
) {
	return f.thread, f.err
}

func (f *fakeFolders) SpacePlace(
	_ context.Context,
	_ string,
) (
	place access.Place,
	err error,
) {
	return f.space, f.err
}

func (f *fakeFolders) IgnoreSources(
	_ context.Context,
	_ string,
) (
	sources []access.Source,
	err error,
) {
	return f.sources, nil
}

type fakeConstraints struct {
	rules []access.Rule
	err   error
}

func (f fakeConstraints) Constraints(
	_ context.Context,
	extension string,
	folderKey string,
) (
	rules []access.Rule,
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

type rig struct {
	engine  *workbench.Engine
	watcher *fakeWatcher
}

func newRig(
	t *testing.T,
) rig {
	t.Helper()
	engine := workbench.New(nopEmitter{})
	t.Cleanup(engine.Close)
	return rig{engine: engine, watcher: &fakeWatcher{}}
}

func (r rig) thread(
	folders *fakeFolders,
	constraints fakeConstraints,
) *access.Service {
	return access.New(folders, constraints, r.engine, r.engine, r.engine, r.watcher)
}

func (r rig) space(
	folders *fakeFolders,
	constraints fakeConstraints,
) *access.Service {
	return access.NewSpace(folders, constraints, r.engine, r.engine, r.engine, r.watcher)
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
	folders := &fakeFolders{thread: access.Place{Root: root, Space: spaceID}}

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
	folders := &fakeFolders{thread: access.Place{Root: threadRoot}, space: access.Place{Root: spaceRoot}}
	tests := []struct {
		name string
		open func(rig) *access.Service
		want string
	}{
		{"thread route uses the thread's cwd", func(r rig) *access.Service { return r.thread(folders, fakeConstraints{}) }, "thread.txt"},
		{"space route uses the space root", func(r rig) *access.Service { return r.space(folders, fakeConstraints{}) }, "space.txt"},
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
		{"missing directory", &fakeFolders{thread: access.Place{Root: t.TempDir()}}, "nope", os.ErrNotExist},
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
	do   func(*access.Service) error
	done func(root string) bool
}

func writeCases() []writeCase {
	ctx := context.Background()
	return []writeCase{
		{"create file", func(a *access.Service) error { return a.CreateFile(ctx, threadID, "new.txt") }, func(r string) bool { return exists(filepath.Join(r, "new.txt")) }},
		{"create dir", func(a *access.Service) error { return a.CreateDir(ctx, threadID, "newdir") }, func(r string) bool { return exists(filepath.Join(r, "newdir")) }},
		{"copy", func(a *access.Service) error { return a.Copy(ctx, threadID, "a.txt", "copy.txt") }, func(r string) bool { return exists(filepath.Join(r, "copy.txt")) }},
		{"rename", func(a *access.Service) error { return a.Rename(ctx, threadID, "a.txt", "b.txt") }, func(r string) bool { return exists(filepath.Join(r, "b.txt")) }},
		{"delete", func(a *access.Service) error { return a.Delete(ctx, threadID, "a.txt") }, func(r string) bool { return !exists(filepath.Join(r, "a.txt")) }},
	}
}

func TestWrites(
	t *testing.T,
) {
	denyWrite := access.Rule{On: "file-write", Effect: "deny", Reason: "Read-only: this branch is locked"}
	denyMove := access.Rule{On: "move", Effect: "deny", Reason: "pinned"}
	owned := access.Place{Space: spaceID, Owner: owner, FolderKey: folder}
	constraintErr := errors.New("store down")
	scenarios := []writeScenario{
		{"unowned thread writes", access.Place{Space: spaceID}, fakeConstraints{rules: []access.Rule{denyWrite}}, nil, ""},
		{"owned without rules writes", owned, fakeConstraints{}, nil, ""},
		{"move constraint does not refuse", owned, fakeConstraints{rules: []access.Rule{denyMove}}, nil, ""},
		{"file-write deny refuses naming the extension", owned, fakeConstraints{rules: []access.Rule{denyMove, denyWrite}}, fileview.ErrRefused, "refused: git: Read-only: this branch is locked"},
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
	place       access.Place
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
	acc := newRig(t).thread(&fakeFolders{thread: access.Place{Root: root}}, fakeConstraints{})

	err := acc.CreateFile(context.Background(), threadID, "a.txt")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "file access: create file")
}

func TestWrites_SpaceRouteChecksSpaceRootPlace(
	t *testing.T,
) {
	root := seed(t, "a.txt")
	folders := &fakeFolders{space: access.Place{Root: root, Owner: owner, FolderKey: folder}}
	deny := fakeConstraints{rules: []access.Rule{{On: "file-write", Effect: "deny", Reason: "locked"}}}

	err := newRig(t).space(folders, deny).Delete(context.Background(), spaceID, "a.txt")

	require.ErrorIs(t, err, fileview.ErrRefused)
	assert.True(t, exists(filepath.Join(root, "a.txt")))
}

func TestWatch_PassesDefaultExcludeGlobsAndOwnedFolderPatterns(
	t *testing.T,
) {
	root := filepath.Join(t.TempDir(), "space")
	folders := &fakeFolders{
		thread: access.Place{Root: root, Space: spaceID},
		sources: []access.Source{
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
		{"engine refuses the watch", &fakeFolders{thread: access.Place{Root: "/r"}}, watchErr, watchErr},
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

func TestReissue(
	t *testing.T,
) {
	root := filepath.Join(t.TempDir(), "space")
	folders := &fakeFolders{thread: access.Place{Root: root, Space: spaceID}}
	r := newRig(t)
	acc := r.thread(folders, fakeConstraints{})
	ctx := context.Background()
	require.NoError(t, acc.Watch(ctx, threadID, keyOne))
	require.NoError(t, acc.Watch(ctx, threadID, keyTwo))
	acc.Unwatch(keyTwo)
	r.watcher.calls = nil
	folders.sources = []access.Source{{Base: filepath.Join(root, "wt"), Lines: []string{"dist"}}}

	require.NoError(t, acc.Reissue(ctx, "other"))
	assert.Empty(t, r.watcher.calls)

	require.NoError(t, acc.Reissue(ctx, spaceID))
	require.Len(t, r.watcher.calls, 1)
	assert.Equal(t, keyOne, r.watcher.calls[0].key)
	assert.Equal(t, []string{"wt/**/dist"}, r.watcher.calls[0].patterns)
	assert.Equal(t, []string{keyTwo}, r.watcher.unwatched)
}

func TestReissue_ReportsEngineFailure(
	t *testing.T,
) {
	folders := &fakeFolders{thread: access.Place{Root: "/r", Space: spaceID}}
	r := newRig(t)
	acc := r.thread(folders, fakeConstraints{})
	require.NoError(t, acc.Watch(context.Background(), threadID, keyOne))
	watchErr := errors.New("limit")
	r.watcher.err = watchErr

	err := acc.Reissue(context.Background(), spaceID)

	require.ErrorIs(t, err, watchErr)
}
