package zone

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeWatch struct {
	waiting chan struct{}
	changes chan error
	closed  chan struct{}
}

func newFakeWatch() *fakeWatch {
	return &fakeWatch{waiting: make(chan struct{}), changes: make(chan error), closed: make(chan struct{})}
}

func (w *fakeWatch) Wait() error {
	w.waiting <- struct{}{}
	return <-w.changes
}

func (w *fakeWatch) Close() error {
	close(w.closed)
	return nil
}

func (w *fakeWatch) report() {
	w.changes <- nil
	<-w.waiting
}

type logged chan string

func (l logged) Write(line []byte) (
	written int,
	err error,
) {
	l <- string(line)
	return len(line), nil
}

func followed(
	ctx context.Context,
	t *testing.T,
	watched watch,
	handler slog.Handler,
) (
	local *localZone,
	file string,
) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "berlin.tzif"))
	require.NoError(t, err)
	file = filepath.Join(t.TempDir(), "localtime")
	require.NoError(t, os.WriteFile(file, data, 0o600))
	local, err = follow(ctx, file, watched, slog.New(handler))
	require.NoError(t, err)
	return local, file
}

func TestLocalZone_SaysNothingUnlessTheZoneChanged(t *testing.T) {
	tests := []struct {
		name    string
		content func(before []byte) []byte
	}{
		{"the same zone again", func(before []byte) []byte { return before }},
		{"a file that is no zone", func([]byte) []byte { return []byte("half written") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			watched := newFakeWatch()
			local, file := followed(t.Context(), t, watched, slog.DiscardHandler)
			<-watched.waiting
			before, err := os.ReadFile(file)
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(file, tt.content(before), 0o600))

			watched.report()

			assert.Empty(t, local.Changed())
			moment, err := local.Resolve("2026-12-31T09:00")
			require.NoError(t, err)
			assert.Equal(t, 8, moment.UTC().Hour())
		})
	}
}

func TestLocalZone_ClosesTheWatchWhenTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	watched := newFakeWatch()
	followed(ctx, t, watched, slog.DiscardHandler)
	<-watched.waiting

	cancel()

	<-watched.closed
	watched.changes <- os.ErrClosed
}

func TestLocalZone_StopsFollowingWhenTheWatchFails(t *testing.T) {
	watched := newFakeWatch()
	lines := make(logged, 1)
	followed(t.Context(), t, watched, slog.NewTextHandler(lines, nil))
	<-watched.waiting

	watched.changes <- errors.New("broken")

	assert.Contains(t, <-lines, "stopped following")
}

func zoneFile(
	t *testing.T,
	name string,
) (data []byte) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)
	return data
}

func hourInUTC(
	t *testing.T,
	local *localZone,
) (hour int) {
	t.Helper()
	moment, err := local.Resolve("2026-12-31T09:00")
	require.NoError(t, err)
	return moment.UTC().Hour()
}

func TestLocalZone_AFileTakenAwayKeepsTheZoneUntilAnotherIsThere(t *testing.T) {
	watched := newFakeWatch()
	local, file := followed(t.Context(), t, watched, slog.DiscardHandler)
	<-watched.waiting

	require.NoError(t, os.Remove(file))
	watched.report()

	assert.Empty(t, local.Changed())
	assert.Equal(t, 8, hourInUTC(t, local))

	require.NoError(t, os.WriteFile(file, zoneFile(t, "tokyo.tzif"), 0o600))
	watched.report()

	assert.Len(t, local.Changed(), 1)
	assert.Equal(t, 0, hourInUTC(t, local))
}

func TestLocalZone_AFileThatCannotBeReadKeepsTheZone(t *testing.T) {
	watched := newFakeWatch()
	local, file := followed(t.Context(), t, watched, slog.DiscardHandler)
	<-watched.waiting

	require.NoError(t, os.Remove(file))
	require.NoError(t, os.Mkdir(file, 0o700))
	watched.report()

	assert.Empty(t, local.Changed())
	assert.Equal(t, 8, hourInUTC(t, local))
}
