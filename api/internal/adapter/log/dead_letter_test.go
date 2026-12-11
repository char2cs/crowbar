package log_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	buslog "github.com/char2cs/crowbar/api/internal/adapter/log"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func letter(
	subscriber string,
	source string,
	seq int64,
	reason string,
) event.Letter {
	return event.Letter{
		Subscriber: subscriber,
		Target:     "thread-1",
		Source:     source,
		Seq:        seq,
		Name:       "thread.created",
		Payload:    []byte(`{"a":1}`),
		Reason:     reason,
		Attempts:   5,
		Created:    epoch(),
	}
}

func putAll(
	ctx context.Context,
	t *testing.T,
	l *buslog.Log,
	letters []event.Letter,
) {
	t.Helper()
	for _, put := range letters {
		require.NoError(t, l.Put(ctx, put))
	}
}

func reasons(
	letters []event.Letter,
) (
	out []string,
) {
	for _, d := range letters {
		out = append(out, d.Reason)
	}
	return out
}

func TestPutKeepsOneLetterPerSubscriberSourceAndSeq(t *testing.T) {
	ctx := context.Background()
	l := openLog(t)
	require.NoError(t, l.Put(ctx, letter("git", "agents.db", 1, "boom")))
	require.NoError(t, l.Put(ctx, letter("git", "agents.db", 1, "still boom")))
	require.NoError(t, l.Put(ctx, letter("app", "agents.db", 1, "boom")))

	tests := []struct {
		name       string
		subscriber string
		want       []string
	}{
		{name: "replaced", subscriber: "git", want: []string{"still boom"}},
		{name: "other subscriber", subscriber: "app", want: []string{"boom"}},
		{name: "none", subscriber: "nobody", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := l.List(ctx, tt.subscriber)
			require.NoError(t, err)
			require.Equal(t, tt.want, reasons(got))
		})
	}
}

func TestListRoundTripsEveryFieldInCreationOrder(t *testing.T) {
	ctx := context.Background()
	l := openLog(t)
	later := letter("git", "agents.db", 2, "later")
	later.Created = epoch().Add(time.Minute)
	earlier := letter("git", "folder.db", 1, "earlier")
	require.NoError(t, l.Put(ctx, later))
	require.NoError(t, l.Put(ctx, earlier))

	got, err := l.List(ctx, "git")

	require.NoError(t, err)
	require.Len(t, got, 2)
	require.True(t, got[0].Created.Equal(earlier.Created))
	got[0].Created = earlier.Created
	got[1].Created = later.Created
	require.Equal(t, []event.Letter{earlier, later}, got)
}

func TestDeleteRemovesOnlyTheNamedLetter(t *testing.T) {
	ctx := context.Background()
	l := openLog(t)
	require.NoError(t, l.Put(ctx, letter("git", "agents.db", 1, "one")))
	require.NoError(t, l.Put(ctx, letter("git", "agents.db", 2, "two")))

	require.NoError(t, l.Delete(ctx, "git", "agents.db", 1))

	got, err := l.List(ctx, "git")
	require.NoError(t, err)
	require.Equal(t, []string{"two"}, reasons(got))
}

func TestCountSpansEverySubscriber(t *testing.T) {
	ctx := context.Background()
	l := openLog(t)
	tests := []struct {
		name string
		put  []event.Letter
		want int
	}{
		{name: "empty", want: 0},
		{name: "two subscribers", put: []event.Letter{
			letter("git", "agents.db", 1, "a"),
			letter("app", "agents.db", 1, "b"),
		}, want: 2},
		{name: "replacing keeps the count", put: []event.Letter{
			letter("git", "agents.db", 1, "c"),
		}, want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			putAll(ctx, t, l, tt.put)
			got, err := l.Count(ctx)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}
