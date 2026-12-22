package watching_test

import (
	"context"
	"strconv"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/file/internal/watching"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
)

type countingWatcher struct {
	mu      sync.Mutex
	running map[string]int
	overlap bool
	live    map[string]bool
}

func (w *countingWatcher) Watch(
	_ string,
	key string,
	_ []string,
	_ []string,
) error {
	w.mark(key, 1)
	defer w.mark(key, -1)
	return nil
}

func (w *countingWatcher) mark(
	key string,
	change int,
) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.running[key] += change
	w.overlap = w.overlap || w.running[key] > 1
	w.live[key] = true
}

func (w *countingWatcher) Unwatch(
	key string,
) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.live[key] = false
}

type changingFolders struct {
	fakeFolders
	mu    sync.Mutex
	count int
}

func (f *changingFolders) IgnoreSources(
	context.Context,
	string,
) (
	[]ignore.Source,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.count++
	return []ignore.Source{{Base: root, Lines: []string{strconv.Itoa(f.count)}}}, nil
}

func TestTurns_OneStartPerViewAtATimeAndNoneAfterItsClose(t *testing.T) {
	const (
		views  = 4
		rounds = 200
	)
	watcher := &countingWatcher{running: map[string]int{}, live: map[string]bool{}}
	bus := &fakeBus{}
	open := watching.NewWatches(&changingFolders{}, watcher, subscriber)
	require.NoError(t, open.Start(t.Context(), bus))
	failures := make(chan error, 2*rounds)
	var running sync.WaitGroup
	for index := range rounds {
		key := strconv.Itoa(index % views)
		running.Go(func() {
			failures <- open.Issue(t.Context(), watching.Watch{Key: key, Root: root, Space: spaceOne})
			open.Close(key)
		})
		running.Go(func() {
			failures <- bus.handler(t.Context(), event.Fact{Name: event.FolderChanged, Space: spaceOne})
		})
	}
	running.Wait()
	close(failures)

	for err := range failures {
		require.NoError(t, err)
	}
	assert.False(t, watcher.overlap)
	for index := range views {
		assert.False(t, watcher.live[strconv.Itoa(index)])
	}
}
