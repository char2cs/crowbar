package log_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/page"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/log"
)

func TestReadFromCursorWithFilter(t *testing.T) {
	onlyFolders := func(f journal.LogFact) bool { return f.Name == "folder.created" }
	tests := []struct {
		name     string
		query    page.Query
		wantSeqs []int64
		wantNext int64
	}{
		{
			name:     "everything after the cursor",
			query:    page.Query{Source: sourceFolder, After: 1, Limit: pageLimit},
			wantSeqs: []int64{2, 3, 4},
			wantNext: 4,
		},
		{
			name:     "filter keeps matches and the cursor passes the rest",
			query:    page.Query{Source: sourceFolder, Limit: pageLimit, Filter: onlyFolders},
			wantSeqs: []int64{1, 3},
			wantNext: 4,
		},
		{
			name:     "limit pages the log",
			query:    page.Query{Source: sourceFolder, Limit: 2},
			wantSeqs: []int64{1, 2},
			wantNext: 2,
		},
		{
			name:     "caught up keeps the cursor",
			query:    page.Query{Source: sourceFolder, After: 4, Limit: pageLimit},
			wantNext: 4,
		},
		{
			name:     "another source is empty",
			query:    page.Query{Source: sourceThread, Limit: pageLimit},
			wantNext: 0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := newLog(t, nil)
			names := []string{"folder.created", "thread.changed", "folder.created", "thread.moved"}
			appendNames(t, l, sourceFolder, names)
			batch, err := l.Read(context.Background(), tc.query)
			require.NoError(t, err)
			require.Equal(t, tc.wantSeqs, seqsOf(batch))
			require.Equal(t, tc.wantNext, batch.Next)
			require.Empty(t, batch.Resync)
		})
	}
}

func TestReadBehindRetentionResyncsOncePerSpace(t *testing.T) {
	tests := []struct {
		name       string
		open       []string
		wantMarker []page.Marker
	}{
		{
			name: "one marker per open space",
			open: []string{"space-a", "space-b"},
			wantMarker: []page.Marker{
				{Source: sourceFolder, Space: "space-a"},
				{Source: sourceFolder, Space: "space-b"},
			},
		},
		{name: "no open space means no marker"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := newLog(t, tc.open)
			appendSource(t, l, sourceFolder, 5)
			require.NoError(t, l.Retain(context.Background(), epoch().Add(30*24*time.Hour)))

			batch, err := l.Read(context.Background(), page.Query{Source: sourceFolder, After: 0, Limit: pageLimit})
			require.NoError(t, err)
			require.Empty(t, batch.Facts)
			require.Equal(t, tc.wantMarker, batch.Resync)
			require.Equal(t, int64(5), batch.Next)

			again, err := l.Read(context.Background(), page.Query{Source: sourceFolder, After: batch.Next, Limit: pageLimit})
			require.NoError(t, err)
			require.Empty(t, again.Resync)
		})
	}
}

func TestReadWrapsFailures(t *testing.T) {
	tests := []struct {
		name string
		log  *log.Log
	}{
		{name: "read", log: log.New(failing{err: errBoom}, spaces{})},
		{name: "spaces", log: log.New(behindRetention{floor: 5}, spaces{err: errBoom})},
		{name: "head", log: log.New(behindRetention{floor: 5, head: errBoom}, spaces{})},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.log.Read(context.Background(), page.Query{Source: sourceFolder, Limit: pageLimit})
			require.ErrorIs(t, err, errBoom)
		})
	}
}

type behindRetention struct {
	failing
	floor int64
	head  error
}

func (b behindRetention) ReadFrom(
	_ context.Context,
	_ string,
	after int64,
	_ int,
) (
	[]journal.LogFact,
	error,
) {
	if after < b.floor {
		return nil, journal.ErrBehindRetention
	}
	return nil, b.head
}

func (b behindRetention) Head(
	context.Context,
	string,
) (
	int64,
	error,
) {
	return b.floor, b.head
}
