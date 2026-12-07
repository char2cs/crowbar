package deadletter_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/deadletter"
)

const (
	subscriberA = "git"
	subscriberB = "notes"
	sourceName  = "space-1"
	reasonText  = "trap"
	maxAttempts = 5
)

var errStore = errors.New("store down")

type fakeClock struct{ now time.Time }

func (c fakeClock) Now() time.Time { return c.now }

type rowKey struct {
	subscriber string
	source     string
	seq        int64
}

type memoryStore struct {
	rows    map[rowKey]deadletter.Letter
	failPut bool
	failGet bool
	failDel bool
}

func bySeq(
	a deadletter.Letter,
	b deadletter.Letter,
) int {
	return int(a.Seq - b.Seq)
}

func newMemoryStore() *memoryStore {
	return &memoryStore{rows: map[rowKey]deadletter.Letter{}}
}

func (s *memoryStore) Put(
	_ context.Context,
	letter deadletter.Letter,
) error {
	if s.failPut {
		return errStore
	}
	s.rows[rowKey{letter.Subscriber, letter.Source, letter.Seq}] = letter
	return nil
}

func (s *memoryStore) List(
	_ context.Context,
	subscriber string,
) (
	letters []deadletter.Letter,
	err error,
) {
	if s.failGet {
		return nil, errStore
	}
	for k, letter := range s.rows {
		if k.subscriber == subscriber {
			letters = append(letters, letter)
		}
	}
	slices.SortFunc(letters, bySeq)
	return letters, nil
}

func (s *memoryStore) Delete(
	_ context.Context,
	subscriber string,
	source string,
	seq int64,
) error {
	if s.failDel {
		return errStore
	}
	delete(s.rows, rowKey{subscriber, source, seq})
	return nil
}

func sample(
	subscriber string,
	seq int64,
) deadletter.Letter {
	return deadletter.Letter{
		Subscriber: subscriber,
		Target:     "folder-1",
		Source:     sourceName,
		Seq:        seq,
		Name:       "folder.changed",
		Payload:    []byte(`{}`),
		Reason:     reasonText,
		Attempts:   maxAttempts,
	}
}

func TestRecordStoresReasonAttemptsAndTime(t *testing.T) {
	at := time.Unix(100, 0)
	d := deadletter.New(newMemoryStore(), fakeClock{now: at})

	require.NoError(t, d.Record(t.Context(), sample(subscriberA, 7)))

	got, err := d.List(t.Context(), subscriberA)
	require.NoError(t, err)
	want := sample(subscriberA, 7)
	want.Created = at
	require.Equal(t, []deadletter.Letter{want}, got)
}

func TestRecordRejectsIncompleteLetters(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(l *deadletter.Letter)
	}{
		{"no subscriber", func(l *deadletter.Letter) { l.Subscriber = "" }},
		{"no source", func(l *deadletter.Letter) { l.Source = "" }},
		{"no attempts", func(l *deadletter.Letter) { l.Attempts = 0 }},
		{"no reason", func(l *deadletter.Letter) { l.Reason = "" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newMemoryStore()
			d := deadletter.New(store, fakeClock{})
			l := sample(subscriberA, 1)
			tt.mutate(&l)

			err := d.Record(t.Context(), l)

			require.ErrorIs(t, err, deadletter.ErrInvalid)
			require.Empty(t, store.rows)
		})
	}
}

func TestListIsPerSubscriber(t *testing.T) {
	d := deadletter.New(newMemoryStore(), fakeClock{})
	require.NoError(t, d.Record(t.Context(), sample(subscriberA, 2)))
	require.NoError(t, d.Record(t.Context(), sample(subscriberA, 1)))
	require.NoError(t, d.Record(t.Context(), sample(subscriberB, 3)))

	a, err := d.List(t.Context(), subscriberA)
	require.NoError(t, err)
	b, err := d.List(t.Context(), subscriberB)
	require.NoError(t, err)

	require.Len(t, a, 2)
	require.Equal(t, int64(1), a[0].Seq)
	require.Len(t, b, 1)
}

func TestDropRemovesOnlyThatLetter(t *testing.T) {
	d := deadletter.New(newMemoryStore(), fakeClock{})
	require.NoError(t, d.Record(t.Context(), sample(subscriberA, 1)))
	require.NoError(t, d.Record(t.Context(), sample(subscriberA, 2)))
	require.NoError(t, d.Record(t.Context(), sample(subscriberB, 1)))

	require.NoError(t, d.Drop(t.Context(), subscriberA, sourceName, 1))

	a, err := d.List(t.Context(), subscriberA)
	require.NoError(t, err)
	b, err := d.List(t.Context(), subscriberB)
	require.NoError(t, err)
	require.Len(t, a, 1)
	require.Equal(t, int64(2), a[0].Seq)
	require.Len(t, b, 1)
}

func TestLettersSurviveReopen(t *testing.T) {
	store := newMemoryStore()
	first := deadletter.New(store, fakeClock{})
	require.NoError(t, first.Record(t.Context(), sample(subscriberA, 4)))

	reopened := deadletter.New(store, fakeClock{})

	got, err := reopened.List(t.Context(), subscriberA)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, int64(4), got[0].Seq)
	require.Equal(t, maxAttempts, got[0].Attempts)
}

type failure struct {
	name string
	run  func(
		ctx context.Context,
		d *deadletter.Deadletter,
		s *memoryStore,
	) error
}

func failures() []failure {
	return []failure{
		{name: "record", run: failRecord},
		{name: "list", run: failList},
		{name: "drop", run: failDrop},
	}
}

func failRecord(
	ctx context.Context,
	d *deadletter.Deadletter,
	s *memoryStore,
) error {
	s.failPut = true
	return d.Record(ctx, sample(subscriberA, 1))
}

func failList(
	ctx context.Context,
	d *deadletter.Deadletter,
	s *memoryStore,
) error {
	s.failGet = true
	_, err := d.List(ctx, subscriberA)
	return err
}

func failDrop(
	ctx context.Context,
	d *deadletter.Deadletter,
	s *memoryStore,
) error {
	s.failDel = true
	return d.Drop(ctx, subscriberA, sourceName, 1)
}

func TestStoreFailuresAreWrapped(t *testing.T) {
	for _, tt := range failures() {
		t.Run(tt.name, func(t *testing.T) {
			store := newMemoryStore()

			err := tt.run(t.Context(), deadletter.New(store, fakeClock{}), store)

			require.ErrorIs(t, err, errStore)
		})
	}
}
