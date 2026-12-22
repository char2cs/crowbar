package thread

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSightingOfReadsThreadFramesOnly(t *testing.T) {
	at := time.Unix(1, 0)
	tests := []struct {
		name  string
		frame string
		want  sighting
		found bool
	}{
		{name: "a thread", frame: `{"kind":"thread","id":"t","data":{"state":"pending"}}`, want: sighting{thread: "t", state: pending, at: at}, found: true},
		{name: "a folder with an object state", frame: `{"kind":"folder","id":"t","data":{"state":{"kind":"ready"}}}`},
		{name: "a gone thread", frame: `{"kind":"thread","id":"t"}`},
		{name: "not json", frame: `{`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, found := sightingOf([]byte(tc.frame), at)
			require.Equal(t, tc.found, found)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestAwaitShownTakesTheFirstFrameThatShowsTheChat(t *testing.T) {
	seen := make(chan sighting, 4)
	seen <- sighting{thread: "other", state: pending, at: time.Unix(1, 0)}
	seen <- sighting{thread: "t", state: "failed", at: time.Unix(2, 0)}
	seen <- sighting{thread: "t", state: ready, at: time.Unix(3, 0)}
	at, err := awaitShown(context.Background(), seen, "t")
	require.NoError(t, err)
	require.Equal(t, time.Unix(3, 0), at)
}

func TestAwaitShownGivesUp(t *testing.T) {
	ended := make(chan sighting)
	close(ended)
	_, err := awaitShown(context.Background(), ended, "t")
	require.ErrorIs(t, err, errStreamEnded)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = awaitShown(cancelled, make(chan sighting), "t")
	require.ErrorIs(t, err, context.Canceled)
}
