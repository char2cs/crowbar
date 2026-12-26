package doc_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/doc"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeWatcher struct {
	log []string
	err error
}

func (f *fakeWatcher) WatchFile(
	path string,
) error {
	f.log = append(f.log, "watch "+path)
	return f.err
}

func (f *fakeWatcher) UnwatchFile(
	path string,
) {
	f.log = append(f.log, "unwatch "+path)
}

func TestWatches_FollowTheDocumentFromStartToStop(t *testing.T) {
	watcher := &fakeWatcher{}
	resource := doc.NewWatches(watcher)

	require.NoError(t, resource.Start(t.Context(), "/h/notes.md"))
	resource.Stop(t.Context(), "/h/notes.md")

	assert.Equal(t, []string{"watch /h/notes.md", "unwatch /h/notes.md"}, watcher.log)
}

func TestWatches_TheWatchLimitKeepsItsCode(t *testing.T) {
	resource := doc.NewWatches(&fakeWatcher{err: problem.New(problem.WatchLimit, "watch limit")})

	err := resource.Start(t.Context(), "/h/notes.md")

	assert.Equal(t, problem.WatchLimit, problem.CodeOf(err))
}
