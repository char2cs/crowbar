package feed_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/feed"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"

	"github.com/char2cs/crowbar/api/internal/engine/agent"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
)

func TestFeeds(t *testing.T) {
	t.Parallel()

	subscribe := func(id string) func(feed.Feed) error {
		return func(usecase feed.Feed) error {
			_, err := usecase.Subscribe(t.Context(), id, -50, 4096)
			return err
		}
	}
	rows := func(id string) func(feed.Feed) error {
		return func(usecase feed.Feed) error {
			_, err := usecase.Rows(t.Context(), id, 30, 2048)
			return err
		}
	}
	row := func(id string) func(feed.Feed) error {
		return func(usecase feed.Feed) error {
			_, err := usecase.Row(t.Context(), id, 7)
			return err
		}
	}
	runErrCases(t, []errCase{
		{Name: "subscribe", Run: subscribe("t1"), Calls: []string{"subscribe t1 -50 4096"}},
		{Name: "subscribe without thread", Run: subscribe(""), Fail: threadargument.ErrThreadRequired},
		{Name: "rows", Run: rows("t1"), Calls: []string{"rows t1 30 2048"}},
		{Name: "rows without thread", Run: rows(""), Fail: threadargument.ErrThreadRequired},
		{Name: "row", Run: row("t1"), Calls: []string{"row t1 7"}},
		{Name: "row without thread", Run: row(""), Fail: threadargument.ErrThreadRequired},
	})
}

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	Err    error
	Calls  []string
	Frames []agent.Frame
	Page   agent.RowsPage
}

func (f *fakeEngine) record(
	format string,
	args ...any,
) error {
	f.Calls = append(f.Calls, fmt.Sprintf(format, args...))
	return f.Err
}

func (f *fakeEngine) Subscribe(
	_ context.Context,
	threadID string,
	since int64,
	windowBytes int64,
) (
	frames <-chan agent.Frame,
	err error,
) {
	closed := make(chan agent.Frame, len(f.Frames))
	for _, frame := range f.Frames {
		closed <- frame
	}
	close(closed)
	return closed, f.record("subscribe %s %d %d", threadID, since, windowBytes)
}

func (f *fakeEngine) Rows(
	_ context.Context,
	threadID string,
	before int64,
	bytes int64,
) (
	agent.RowsPage,
	error,
) {
	return f.Page, f.record("rows %s %d %d", threadID, before, bytes)
}

func (f *fakeEngine) Row(
	_ context.Context,
	threadID string,
	seq int64,
) (
	ledgerrow.Row,
	error,
) {
	return ledgerrow.Row{}, f.record("row %s %d", threadID, seq)
}

func newService(
	fake *fakeEngine,
) feed.Feed {
	return feed.New(fake)
}

type errCase struct {
	Name  string
	Run   func(feed.Feed) error
	Fail  error
	Calls []string
}

func runErrCases(
	t *testing.T,
	cases []errCase,
) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			checkCase(t, tc)
		})
	}
}

func checkCase(
	t *testing.T,
	tc errCase,
) {
	t.Helper()
	fake := &fakeEngine{}
	err := tc.Run(newService(fake))
	if tc.Fail != nil {
		require.ErrorIs(t, err, tc.Fail)
		assert.Empty(t, fake.Calls)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, tc.Calls, fake.Calls)

	failing := &fakeEngine{Err: errEngine}
	require.ErrorIs(t, tc.Run(newService(failing)), errEngine)
}
