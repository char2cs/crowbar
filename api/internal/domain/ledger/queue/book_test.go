package queue_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/queue"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func queued(
	t *testing.T,
	id string,
) row.Row {
	t.Helper()
	return rowOf(t, row.KindPromptQueued, queue.Message{RequestID: id, Text: "text of " + id})
}

func rowOf(
	t *testing.T,
	kind row.Kind,
	body any,
) row.Row {
	t.Helper()
	r, err := row.NewRow(kind, "", "", body)
	require.NoError(t, err)
	return r
}

func held(
	t *testing.T,
	requestID string,
) row.Row {
	t.Helper()
	return rowOf(t, row.KindQueue, queue.Hold{Phase: queue.Held, RequestID: requestID, Reason: "why"})
}

func bookOf(
	t *testing.T,
	ids ...string,
) (
	book queue.Book,
) {
	t.Helper()
	for _, id := range ids {
		book.Add(queued(t, id))
	}
	return book
}

func idsOf(book queue.Book) (ids []string) {
	for _, message := range book.Waiting() {
		ids = append(ids, message.RequestID)
	}
	return ids
}

func TestBook_KeepsTheOrderAndTakesARequestOnce(t *testing.T) {
	first := rowOf(t, row.KindPromptQueued, queue.Message{RequestID: "again", Text: "x", First: true})
	tests := []struct {
		name string
		run  func(book *queue.Book)
		want []string
	}{
		{name: "oldest first", run: func(*queue.Book) {}, want: []string{"a", "b", "c"}},
		{name: "the same request twice", run: func(book *queue.Book) { book.Add(queued(t, "a")) }, want: []string{"a", "b", "c"}},
		{name: "one that goes back to the head", run: func(book *queue.Book) { book.Add(first) }, want: []string{"again", "a", "b", "c"}},
		{name: "one that was sent", run: func(book *queue.Book) { book.Close("a") }, want: []string{"b", "c"}},
		{name: "one that was taken out", run: func(book *queue.Book) { book.Withdraw("b", "") }, want: []string{"a", "c"}},
		{
			name: "one that was taken out and comes again",
			run:  func(book *queue.Book) { book.Withdraw("b", ""); book.Add(queued(t, "b")) },
			want: []string{"a", "c"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			book := bookOf(t, "a", "b", "c")

			tt.run(&book)

			assert.Equal(t, tt.want, idsOf(book))
		})
	}
}

func TestBook_AHoldEndsWithWhatItIsAbout(t *testing.T) {
	tests := []struct {
		name string
		hold string
		run  func(book *queue.Book)
		want bool
	}{
		{name: "nothing happened", run: func(*queue.Book) {}, want: true},
		{name: "it was released", run: func(book *queue.Book) { book.Hold(rowOf(t, row.KindQueue, queue.Hold{Phase: queue.Released})) }},
		{name: "the message it is about left", hold: "a", run: func(book *queue.Book) { book.Withdraw("a", "") }},
		{name: "another message left", hold: "a", run: func(book *queue.Book) { book.Withdraw("b", "") }, want: true},
		{name: "one of two left a hold of the whole queue", run: func(book *queue.Book) { book.Close("a") }, want: true},
		{name: "the last one left", run: func(book *queue.Book) { book.Close("a"); book.Close("b") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			book := bookOf(t, "a", "b")
			book.Hold(held(t, tt.hold))

			tt.run(&book)

			_, got := book.Held()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestBook_AnEmptyQueueCannotBeHeld(t *testing.T) {
	var book queue.Book

	book.Hold(held(t, ""))

	_, got := book.Held()
	assert.False(t, got)
}

func TestBook_CloneIsIndependentOfTheOriginal(t *testing.T) {
	book := bookOf(t, "a", "b")

	clone := book.Clone()
	clone.Withdraw("a", "")

	assert.Equal(t, []string{"a", "b"}, idsOf(book))
	assert.False(t, book.IsWithdrawn("a"))
	assert.True(t, clone.IsWithdrawn("a"))
}

func TestBook_AFailedMessageStopsWhatWaitsBehindItUntilItIsSentAgain(t *testing.T) {
	book := bookOf(t, "q2")

	book.Fail("q1", "session_lost")

	hold, stopped := book.Held()
	assert.True(t, stopped)
	assert.Equal(t, queue.Hold{Phase: queue.Held, RequestID: "q1", Reason: "session_lost"}, hold)
	book.Fail("other", "not_started")
	book.Retry("other")
	_, stopped = book.Held()
	assert.True(t, stopped, "the first failure is the one that counts")
	book.Retry("q1")
	_, stopped = book.Held()
	assert.False(t, stopped)
}
