package log_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	buslog "github.com/char2cs/crowbar/api/internal/adapter/log"
)

func reasons(
	letters []buslog.DeadLetter,
) (
	out []string,
) {
	for _, d := range letters {
		out = append(out, d.Reason)
	}
	return out
}

func TestDeadLettersAreKeyedByEventAndSubscriber(t *testing.T) {
	ctx := context.Background()
	l := openLog(t)
	letter := buslog.DeadLetter{
		EventID:    "e1",
		Subscriber: "git",
		Attempts:   5,
		Reason:     "boom",
		Failed:     epoch(),
	}
	retried := letter
	retried.Reason = "still boom"
	other := letter
	other.Subscriber = "app"

	require.NoError(t, l.Park(ctx, letter))
	require.NoError(t, l.Park(ctx, retried))
	require.NoError(t, l.Park(ctx, other))

	tests := []struct {
		name       string
		subscriber string
		want       []string
	}{
		{name: "git", subscriber: "git", want: []string{"still boom"}},
		{name: "app", subscriber: "app", want: []string{"boom"}},
		{name: "none", subscriber: "nobody", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := l.DeadLetters(ctx, tt.subscriber)
			require.NoError(t, err)
			require.Equal(t, tt.want, reasons(got))
		})
	}
}

func TestDeadLettersOrderedByFailureTime(t *testing.T) {
	ctx := context.Background()
	l := openLog(t)
	later := buslog.DeadLetter{EventID: "b", Subscriber: "git", Attempts: 5, Failed: epoch().Add(time.Minute)}
	earlier := buslog.DeadLetter{EventID: "a", Subscriber: "git", Attempts: 5, Failed: epoch()}
	require.NoError(t, l.Park(ctx, later))
	require.NoError(t, l.Park(ctx, earlier))

	got, err := l.DeadLetters(ctx, "git")

	require.NoError(t, err)
	require.Len(t, got, 2)
	require.Equal(t, "a", got[0].EventID)
	require.Equal(t, "b", got[1].EventID)
	require.True(t, got[1].Failed.Equal(epoch().Add(time.Minute)))
}
