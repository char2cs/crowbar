package follow_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/filechange"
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
	if len(f.rig.startErrs) > 0 {
		err, f.rig.startErrs = f.rig.startErrs[0], f.rig.startErrs[1:]
	}
	return err
}

func (f fakeTree) Retire() { f.rig.calls <- "retire" }

func (f fakeTree) Stop() { f.rig.calls <- "stop" }

type rig struct {
	t         *testing.T
	base      string
	root      string
	calls     chan string
	changes   chan filechange.Type
	startErrs []error
	buildErr  error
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

func (r *rig) follow(
	t *testing.T,
) follow.Tree {
	t.Helper()
	tree, err := follow.NewTree(r.root, r.build, func(change filechange.Type) { r.changes <- change })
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

	_, err := follow.NewTree(r.root, r.build, func(filechange.Type) {})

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
		{
			name:   "a second time",
			before: func(tree follow.Tree) { _ = tree.Start(context.Background()) },
			want:   owner.ErrAlreadyStarted,
		},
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
