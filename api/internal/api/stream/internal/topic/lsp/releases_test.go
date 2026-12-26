package lsp_test

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence/refcount"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestReleases_ADirectoryIsReleasedWithItsLastScope(t *testing.T) {
	tests := []struct {
		name  string
		start []string
		stop  []string
		want  []string
	}{
		{name: "the only scope", start: []string{"t1"}, stop: []string{"t1"}, want: []string{"/w/a"}},
		{name: "one of two that share it", start: []string{"t1", "t2"}, stop: []string{"t1"}},
		{name: "both that share it", start: []string{"t1", "t2"}, stop: []string{"t1", "t2"}, want: []string{"/w/a"}},
		{name: "two directories", start: []string{"t1", "s1"}, stop: []string{"s1"}, want: []string{"/w/b"}},
		{name: "a scope never started", stop: []string{"t1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := diagnosed()

			startThenStop(t, lsp.NewReleases(located(), held), tt.start, tt.stop)

			assert.Equal(t, tt.want, held.released)
		})
	}
}

func startThenStop(
	t *testing.T,
	resource refcount.Resource,
	start []string,
	stop []string,
) {
	t.Helper()
	for _, id := range start {
		require.NoError(t, resource.Start(t.Context(), id))
	}
	for _, id := range stop {
		resource.Stop(t.Context(), id)
	}
}

func TestReleases_ReleasesWhereAScopeIsNowAndWhereItStarted(t *testing.T) {
	tests := []struct {
		name  string
		start []string
		moved map[string]string
		gone  string
		stop  []string
		want  []string
	}{
		{name: "a moved scope leaves both directories", start: []string{"t1"}, moved: map[string]string{"t1": "/w/b"}, stop: []string{"t1"}, want: []string{"/w/a", "/w/b"}},
		{name: "a directory another scope moved into is kept", start: []string{"t1", "s1"}, moved: map[string]string{"t1": "/w/b"}, stop: []string{"s1"}},
		{name: "a deleted scope leaves where it started", start: []string{"t1"}, gone: "t1", stop: []string{"t1"}, want: []string{"/w/a"}},
		{name: "a deleted scope still holds where it started", start: []string{"t1", "t2"}, gone: "t1", stop: []string{"t2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			locator, held := located(), diagnosed()
			resource := lsp.NewReleases(locator, held)
			startThenStop(t, resource, tt.start, nil)
			maps.Copy(locator.roots, tt.moved)
			delete(locator.roots, tt.gone)

			startThenStop(t, resource, nil, tt.stop)

			assert.Equal(t, tt.want, held.released)
		})
	}
}

func TestReleases_AnUnknownIDDoesNotStart(t *testing.T) {
	err := lsp.NewReleases(located(), diagnosed()).Start(t.Context(), "nope")

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}
