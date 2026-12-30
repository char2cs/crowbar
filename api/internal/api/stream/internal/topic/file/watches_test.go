package file_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/file"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeViewer struct {
	watched   []string
	unwatched []string
	err       error
}

func (f *fakeViewer) Watch(
	_ context.Context,
	id string,
	key string,
) error {
	f.watched = append(f.watched, id+"/"+key)
	return f.err
}

func (f *fakeViewer) Unwatch(
	key string,
) {
	f.unwatched = append(f.unwatched, key)
}

func TestWatches_StartWatchesThroughTheViewerOfTheKind(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		threads []string
		spaces  []string
		rows    []string
	}{
		{name: "a thread", id: "thread-1", threads: []string{"thread-1/thread-1"}},
		{name: "a space", id: "space-1", spaces: []string{"space-1/space-1"}},
		{name: "a row", id: "row-1", rows: []string{"row-1/row-1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			threads, spaces, rows := &fakeViewer{}, &fakeViewer{}, &fakeViewer{}
			resource := file.NewWatches(held(), threads, spaces, rows)

			require.NoError(t, resource.Start(t.Context(), tt.id))
			resource.Stop(t.Context(), tt.id)

			assert.Equal(t, tt.threads, threads.watched)
			assert.Equal(t, tt.spaces, spaces.watched)
			assert.Equal(t, []string{tt.id}, threads.unwatched)
			assert.Equal(t, []string{tt.id}, spaces.unwatched)
			assert.Equal(t, tt.rows, rows.watched)
			assert.Equal(t, []string{tt.id}, rows.unwatched)
		})
	}
}

func TestWatches_AStartThatFailsKeepsItsCode(t *testing.T) {
	limit := problem.New(problem.WatchLimit, "watch limit")
	tests := []struct {
		name    string
		id      string
		threads error
		want    problem.Code
	}{
		{name: "nothing there", id: "nope", want: problem.NotFound},
		{name: "the watch limit", id: "thread-1", threads: limit, want: problem.WatchLimit},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resource := file.NewWatches(held(), &fakeViewer{err: tt.threads}, &fakeViewer{}, &fakeViewer{})

			err := resource.Start(t.Context(), tt.id)

			assert.Equal(t, tt.want, problem.CodeOf(err))
		})
	}
}
