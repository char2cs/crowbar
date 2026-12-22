package watching_test

import (
	"context"
	"errors"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/file/internal/watching"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
	folderplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

const (
	subscriber = "access-files"
	root       = "/spaces/one"
	spaceOne   = "s1"
	spaceTwo   = "s2"
)

var errBoom = errors.New("boom")

type fakeFolders struct {
	sources map[string][]ignore.Source
	err     error
	reads   []string
	reading func()
}

func (f *fakeFolders) Place(
	context.Context,
	string,
) (
	folderplace.Place,
	error,
) {
	return folderplace.Place{}, nil
}

func (f *fakeFolders) SpacePlace(
	context.Context,
	string,
) (
	folderplace.Place,
	error,
) {
	return folderplace.Place{}, nil
}

func (f *fakeFolders) IgnoreSources(
	_ context.Context,
	space string,
) (
	[]ignore.Source,
	error,
) {
	f.reads = append(f.reads, space)
	if f.reading != nil {
		f.reading()
	}
	return f.sources[space], f.err
}

func (f *fakeFolders) ignore(
	space string,
	line string,
) {
	f.sources[space] = []ignore.Source{{Base: root, Lines: []string{line}}}
}

type watched struct {
	key      string
	patterns []string
}

type fakeWatcher struct {
	ops       []string
	calls     []watched
	unwatched []string
	failures  map[string]error
}

func (w *fakeWatcher) Watch(
	_ string,
	key string,
	_ []string,
	patterns []string,
) error {
	w.ops = append(w.ops, "watch "+key)
	w.calls = append(w.calls, watched{key: key, patterns: patterns})
	return w.failures[key]
}

func (w *fakeWatcher) Unwatch(
	key string,
) {
	w.ops = append(w.ops, "unwatch "+key)
	w.unwatched = append(w.unwatched, key)
}

type fakeBus struct {
	name    string
	handler func(ctx context.Context, fact event.Fact) error
	err     error
}

func (b *fakeBus) Subscribe(
	_ context.Context,
	name string,
	_ map[string]int64,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	b.name = name
	b.handler = handler
	return b.err
}

type rig struct {
	open    watching.Watches
	folders *fakeFolders
	watcher *fakeWatcher
	bus     *fakeBus
}

func started(
	t *testing.T,
) (
	r rig,
) {
	t.Helper()
	r = rig{
		folders: &fakeFolders{sources: map[string][]ignore.Source{}},
		watcher: &fakeWatcher{failures: map[string]error{}},
		bus:     &fakeBus{},
	}
	r.open = watching.NewWatches(r.folders, r.watcher, subscriber)
	require.NoError(t, r.open.Start(t.Context(), r.bus))
	return r
}

func (r rig) watch(
	t *testing.T,
	key string,
	space string,
) {
	t.Helper()
	require.NoError(t, r.open.Issue(t.Context(), watching.Watch{Key: key, Root: root, Space: space}))
}

func (r rig) deliver(
	t *testing.T,
	name event.Name,
	space string,
) error {
	t.Helper()
	return r.bus.handler(t.Context(), event.Fact{Name: name, Space: space})
}

func (r rig) forget() {
	r.watcher.calls = nil
	r.folders.reads = nil
}

func TestRegistry_Issue(t *testing.T) {
	r := started(t)
	r.folders.ignore(spaceOne, "dist")

	r.watch(t, "k1", spaceOne)

	assert.Equal(t, subscriber, r.bus.name)
	assert.Equal(t, []watched{{key: "k1", patterns: []string{"dist"}}}, r.watcher.calls)
}

func TestRegistry_IssueFailures(t *testing.T) {
	tests := []struct {
		name  string
		setup func(r rig)
	}{
		{"patterns unreadable", func(r rig) { r.folders.err = errBoom }},
		{"watch refused", func(r rig) { r.watcher.failures["k1"] = errBoom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := started(t)
			tc.setup(r)

			err := r.open.Issue(t.Context(), watching.Watch{Key: "k1", Root: root, Space: spaceOne})

			require.ErrorIs(t, err, errBoom)
			r.folders.err = nil
			r.forget()
			r.folders.ignore(spaceOne, "dist")
			require.NoError(t, r.deliver(t, event.FolderChanged, spaceOne))
			assert.Empty(t, r.watcher.calls)
		})
	}
}

func TestRegistry_Close(t *testing.T) {
	r := started(t)
	r.watch(t, "k1", spaceOne)
	r.forget()

	r.open.Close("k1")
	r.folders.ignore(spaceOne, "dist")

	require.NoError(t, r.deliver(t, event.FolderChanged, spaceOne))
	require.NoError(t, r.deliver(t, event.ExtensionChanged, ""))
	assert.Equal(t, []string{"k1"}, r.watcher.unwatched)
	assert.Empty(t, r.watcher.calls)
	assert.Empty(t, r.folders.reads)
}

func TestRegistry_ACloseDuringAReissueStaysClosed(t *testing.T) {
	r := started(t)
	r.watch(t, "k1", spaceOne)
	r.folders.ignore(spaceOne, "dist")
	closed := make(chan struct{})
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	r.folders.reading = func() {
		go func() {
			defer close(closed)
			r.open.Close("k1")
		}()
		runtime.Gosched()
	}

	require.NoError(t, r.deliver(t, event.FolderChanged, spaceOne))
	<-closed

	assert.Equal(t, "unwatch k1", r.watcher.ops[len(r.watcher.ops)-1])
}

func TestRegistry_StartFailure(t *testing.T) {
	bus := &fakeBus{err: errBoom}
	open := watching.NewWatches(&fakeFolders{}, &fakeWatcher{}, subscriber)

	require.ErrorIs(t, open.Start(t.Context(), bus), errBoom)
}
