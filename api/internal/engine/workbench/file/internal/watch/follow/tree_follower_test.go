package follow_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/follow"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/owner"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/subtree"
)

var errNoTree = errors.New("no tree")

type fakeTree struct{ rig *rig }

func (f fakeTree) Start(
	context.Context,
) (
	err error,
) {
	f.rig.calls <- "start"
	if starting := f.rig.starting; starting != nil {
		f.rig.starting = nil
		starting()
	}
	if len(f.rig.startErrs) > 0 {
		err, f.rig.startErrs = f.rig.startErrs[0], f.rig.startErrs[1:]
	}
	return err
}

func (f fakeTree) Retire() { f.rig.calls <- "retire" }

func (f fakeTree) Stop() { f.rig.calls <- "stop" }

type rig struct {
	t           *testing.T
	base        string
	root        string
	calls       chan string
	changes     chan filechange.Type
	startErrs   []error
	lookoutErrs []error
	buildErr    error
	starting    func()
}

func newRig(
	t *testing.T,
) *rig {
	t.Helper()
	base := t.TempDir()
	return &rig{
		t:       t,
		base:    base,
		root:    filepath.Join(base, "root"),
		calls:   make(chan string, 32),
		changes: make(chan filechange.Type, 32),
	}
}

func (r *rig) build(
	string,
	subtree.Anchor,
) (
	follow.Tree,
	error,
) {
	if r.buildErr != nil {
		return nil, r.buildErr
	}
	return fakeTree{rig: r}, nil
}

func (r *rig) lookout(
	_ string,
	anchor subtree.Anchor,
) (
	tree follow.Tree,
	err error,
) {
	if len(r.lookoutErrs) > 0 {
		err, r.lookoutErrs = r.lookoutErrs[0], r.lookoutErrs[1:]
	}
	if err != nil {
		return nil, err
	}
	return subtree.NewLookout(anchor), nil
}

func (r *rig) follow(
	t *testing.T,
) follow.Tree {
	t.Helper()
	tree, err := follow.NewTree(r.root, r.build, r.lookout, func(change filechange.Type) { r.changes <- change })
	require.NoError(t, err)
	t.Cleanup(tree.Stop)
	return tree
}

func (r *rig) mkdir(
	name string,
) {
	r.t.Helper()
	require.NoError(r.t, os.Mkdir(filepath.Join(r.base, name), 0o700))
}

func (r *rig) remove(
	name string,
) {
	r.t.Helper()
	require.NoError(r.t, os.Remove(filepath.Join(r.base, name)))
}

func (r *rig) touch() {
	r.t.Helper()
	require.NoError(r.t, os.Chmod(r.root, 0o750))
	r.mkdir("beside")
}

func (r *rig) called() (
	calls []string,
) {
	for len(r.calls) > 0 {
		calls = append(calls, <-r.calls)
	}
	return calls
}

func TestNewTree_RefusesWhatCannotBeBuilt(t *testing.T) {
	r := newRig(t)
	r.buildErr = errNoTree

	_, err := follow.NewTree(r.root, r.build, r.lookout, func(filechange.Type) {})

	assert.ErrorIs(t, err, errNoTree)
}

func TestTree_EndsWhatItStarted(t *testing.T) {
	tests := []struct {
		name string
		end  func(tree follow.Tree)
		want []string
	}{
		{name: "stop", end: follow.Tree.Stop, want: []string{"start", "stop"}},
		{name: "retire", end: follow.Tree.Retire, want: []string{"start", "retire", "stop"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.mkdir("root")
			tree := r.follow(t)
			require.NoError(t, tree.Start(t.Context()))

			tt.end(tree)

			assert.Equal(t, tt.want, r.called())
		})
	}
}

func apply(
	step func(tree follow.Tree),
	tree follow.Tree,
) {
	if step != nil {
		step(tree)
	}
}

func TestTree_Start(t *testing.T) {
	tests := []struct {
		name   string
		before func(tree follow.Tree)
		starts []error
		want   error
	}{
		{name: "fails as the tree fails", starts: []error{errNoTree}, want: errNoTree},
		{name: "after stop", before: follow.Tree.Stop, want: context.Canceled},
		{name: "after retire", before: follow.Tree.Retire, want: context.Canceled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.mkdir("root")
			r.startErrs = tt.starts
			tree := r.follow(t)
			apply(tt.before, tree)

			err := tree.Start(t.Context())

			assert.ErrorIs(t, err, tt.want)
		})
	}
}

func TestTree_StartsOnlyOnce(t *testing.T) {
	r := newRig(t)
	r.mkdir("root")
	tree := r.follow(t)
	require.NoError(t, tree.Start(t.Context()))

	err := tree.Start(t.Context())

	assert.ErrorIs(t, err, owner.ErrAlreadyStarted)
}

func TestTree_ReportsNothingOnceItsContextHasEnded(t *testing.T) {
	r := newRig(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancelled := make(chan struct{})
	r.starting = func() {
		cancel()
		close(cancelled)
	}
	tree := r.follow(t)
	require.NoError(t, tree.Start(ctx))

	r.mkdir("root")
	<-cancelled
	tree.Stop()

	assert.Empty(t, r.changes)
}

func TestTree_StaysQuietAboutAFolderThatWasThere(t *testing.T) {
	r := newRig(t)
	r.mkdir("root")

	require.NoError(t, r.follow(t).Start(t.Context()))

	assert.Empty(t, r.changes)
}

func TestTree_ReportsAFolderThatAppearedBeforeItStarted(t *testing.T) {
	r := newRig(t)
	tree := r.follow(t)
	r.mkdir("root")

	require.NoError(t, tree.Start(t.Context()))

	assert.Equal(t, filechange.Created, <-r.changes)
}

func TestTree_WatchesOnWhenTheAppearedFolderCannotBeWatched(t *testing.T) {
	r := newRig(t)
	r.startErrs = []error{errNoTree}
	require.NoError(t, r.follow(t).Start(t.Context()))

	r.mkdir("root")
	require.Equal(t, filechange.Created, <-r.changes)
	r.remove("root")
	require.Equal(t, filechange.Deleted, <-r.changes)
	r.mkdir("root")

	assert.Equal(t, filechange.Created, <-r.changes)
}

func TestTree_SaysNothingAboutWhatIsBesideAMissingFolder(t *testing.T) {
	r := newRig(t)
	require.NoError(t, r.follow(t).Start(t.Context()))
	r.mkdir("beside")
	r.remove("beside")

	r.mkdir("root")

	assert.Equal(t, filechange.Created, <-r.changes)
	assert.Empty(t, r.changes)
}

func TestTree_ReportsAFolderThatLeftBeforeItStarted(t *testing.T) {
	r := newRig(t)
	r.mkdir("root")
	tree := r.follow(t)
	r.remove("root")

	require.NoError(t, tree.Start(t.Context()))

	assert.Equal(t, filechange.Deleted, <-r.changes)
}

func TestTree_WatchesAgainWhatWasReplacedWhileItArmed(t *testing.T) {
	r := newRig(t)
	r.mkdir("root")
	r.starting = func() {
		require.NoError(t, os.Rename(r.root, r.root+".old"))
		r.mkdir("root")
	}

	require.NoError(t, r.follow(t).Start(t.Context()))

	assert.Equal(t, []string{"start", "stop", "start"}, r.called())
}

func TestTree_WatchesAllAgainAfterAPassingFailureWhenItsPathIsTouched(t *testing.T) {
	r := newRig(t)
	r.startErrs = []error{errNoTree}
	require.NoError(t, r.follow(t).Start(t.Context()))
	r.mkdir("root")
	require.Equal(t, filechange.Created, <-r.changes)

	r.touch()

	assert.Equal(t, filechange.Created, <-r.changes)
	assert.Equal(t, []string{"start", "start"}, r.called())
}

func TestTree_IsWokenWhenNothingCouldBeArmed(t *testing.T) {
	r := newRig(t)
	r.startErrs = []error{errNoTree}
	r.lookoutErrs = []error{nil, errNoTree}
	tree := r.follow(t)
	require.NoError(t, tree.Start(t.Context()))
	r.mkdir("root")
	require.Equal(t, filechange.Created, <-r.changes)

	reviver, revivable := tree.(interface{ Revive() })
	require.True(t, revivable)
	reviver.Revive()

	assert.Equal(t, filechange.Created, <-r.changes)
	assert.Equal(t, []string{"start", "start"}, r.called())
}

type skipped []string

func (s skipped) MatchFile(
	path string,
) bool {
	return slices.Contains(s, path)
}

func (s skipped) MatchDir(
	path string,
) bool {
	return slices.Contains(s, path)
}

type files struct{ changed chan string }

func (f files) OnTreeChange(
	_ context.Context,
	_ model.Report,
	evt filechange.Event,
) {
	f.changed <- evt.Path
}

func (f files) firstBelowTheFolder() (
	path string,
) {
	path = <-f.changed
	for path == "." {
		path = <-f.changed
	}
	return path
}

type failingOnce struct {
	follow.Tree
	failed *bool
}

func (f failingOnce) Start(
	ctx context.Context,
) error {
	if !*f.failed {
		*f.failed = true
		return errNoTree
	}
	return f.Tree.Start(ctx)
}

func (r *rig) realTrees(
	seen files,
) follow.Builder {
	failed := new(bool)
	return func(
		root string,
		anchor subtree.Anchor,
	) (
		follow.Tree,
		error,
	) {
		tree, err := subtree.New("key", root, nil, skipped{}, model.ReportStale, seen, anchor)
		return failingOnce{Tree: tree, failed: failed}, err
	}
}

func TestTree_ReportsFilesAgainAfterAPassingFailureThoughTheFolderMayBeToldFirst(t *testing.T) {
	r := newRig(t)
	seen := files{changed: make(chan string, 32)}
	tree, err := follow.NewTree(r.root, r.realTrees(seen), r.lookout, func(change filechange.Type) { r.changes <- change })
	require.NoError(t, err)
	t.Cleanup(tree.Stop)
	require.NoError(t, tree.Start(t.Context()))
	r.mkdir("root")
	require.Equal(t, filechange.Created, <-r.changes)
	r.touch()
	require.Equal(t, filechange.Created, <-r.changes)

	require.NoError(t, os.WriteFile(filepath.Join(r.root, "a.txt"), nil, 0o600))

	assert.Equal(t, "a.txt", seen.firstBelowTheFolder())
}
