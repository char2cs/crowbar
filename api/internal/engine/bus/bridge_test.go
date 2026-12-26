package bus_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

func TestDrainRejectsAnOutboxRowItCannotDecode(
	t *testing.T,
) {
	tests := []struct {
		name string
		raw  []byte
	}{
		{"not json", []byte("{")},
		{"causation deeper than allowed", []byte(`{"id":"x","name":"folder.changed","causation":["1","2","3","4","5"]}`)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			b := r.open(t)
			r.table.entries = append(r.table.entries, journal.Entry{Seq: 1, Fact: tt.raw})
			require.Error(t, b.Drain(context.Background()))
		})
	}
}

func TestFactKeepsItsFieldsAcrossTheOutbox(
	t *testing.T,
) {
	r := newRig()
	b := r.open(t)
	in := newInbox()
	require.NoError(t, b.Subscribe(context.Background(), "watcher", nil, in.handle))
	sent := event.Fact{
		ID:      "f1",
		Name:    event.ThreadMoved,
		Target:  "thread-1",
		Space:   "space-1",
		Payload: []byte(`{"to":"folder-b"}`),
		Trace:   "trace-1",
	}
	chain, err := event.Causation{}.Append("origin")
	require.NoError(t, err)
	sent.Causation = chain
	require.NoError(t, b.Publish(context.Background(), nil, sent))
	require.NoError(t, b.Drain(context.Background()))

	got := in.next(t)
	require.Equal(t, sent.ID, got.ID)
	require.Equal(t, sent.Name, got.Name)
	require.Equal(t, sent.Target, got.Target)
	require.Equal(t, sent.Space, got.Space)
	require.JSONEq(t, string(sent.Payload), string(got.Payload))
	require.Equal(t, sent.Trace, got.Trace)
	require.Equal(t, []string{"origin"}, got.Causation.Links())
	require.Equal(t, folderSource, got.Source)
	require.Equal(t, int64(1), got.Seq)
}

func TestFactIsDeadLetteredAfterFiveFailedAttemptsAndItsPartitionContinues(
	t *testing.T,
) {
	r := newRig()
	b := r.open(t)
	attempts := make(chan string, 16)
	require.NoError(t, b.Subscribe(context.Background(), "git", nil, refusal{attempts: attempts}.handle))
	publishAll(t, b, "bad", "good")
	require.NoError(t, b.Drain(context.Background()))

	retryDelays := []time.Duration{time.Second, 5 * time.Second, 30 * time.Second, 5 * time.Minute}
	for _, delay := range retryDelays {
		require.Equal(t, "bad", receive(t, attempts))
		r.clock.release(t, delay)
	}
	require.Equal(t, "bad", receive(t, attempts))
	require.Equal(t, "good", receive(t, attempts))

	select {
	case letter := <-r.store.letters:
		require.Equal(t, "git", letter.Subscriber)
		require.Equal(t, folderSource, letter.Source)
		require.Equal(t, int64(1), letter.Seq)
		require.Equal(t, 5, letter.Attempts)
	case <-time.After(waitLimit):
		t.Fatal("no dead letter was recorded")
	}
}

type refusal struct {
	attempts chan<- string
}

func (r refusal) handle(
	_ context.Context,
	fact event.Fact,
) error {
	r.attempts <- fact.ID
	if fact.ID == "bad" {
		return fmt.Errorf("handler refused %s", fact.ID)
	}
	return nil
}

func receive(
	t *testing.T,
	ch <-chan string,
) string {
	t.Helper()
	select {
	case id := <-ch:
		return id
	case <-time.After(waitLimit):
		t.Fatal("nothing was received")
		return ""
	}
}
