package queue_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	ledgerqueue "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/queue"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/queue"
)

const threadID = "t1"

type world struct {
	mu         sync.Mutex
	st         ledger.State
	seq        int64
	surface    string
	state      string
	missing    error
	atTerminal bool
	admits     error
	delivers   error
	reason     string
	delivered  []ledgerqueue.Message
	queue      queue.Queue
}

func newWorld(
	t *testing.T,
	queued ...string,
) (
	w *world,
) {
	t.Helper()
	w = &world{surface: model.SurfaceChat}
	w.queue = queue.New(queue.Deps{
		Ledger:           w,
		Sweep:            w,
		Record:           w.record,
		AtTerminal:       func(string) bool { return w.atTerminal },
		RequireAccepting: w.accepts,
		Normalise:        normalised,
		Deliver:          w.deliver,
	})
	for _, id := range queued {
		rows, err := ledgerqueue.Add(ledgerqueue.Message{RequestID: id, Text: "text of " + id, Person: true, RetryOf: "before " + id})
		require.NoError(t, err)
		w.apply(rows)
	}
	return w
}

func (w *world) accepts(
	context.Context,
	string,
) error {
	return w.admits
}

func normalised(
	_ string,
	requestID string,
) (
	string,
	error,
) {
	return requestID, nil
}

func (w *world) apply(
	rows []ledger.Row,
) {
	for _, r := range rows {
		w.seq++
		r.Seq = w.seq
		w.st.Apply(r)
	}
}

func (w *world) Do(
	_ context.Context,
	_ string,
	decide func(ledger.State) ([]ledger.Row, error),
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	w.mu.Lock()
	defer w.mu.Unlock()
	rows, err := decide(w.st.Clone())
	if err != nil {
		return nil, ledger.State{}, err
	}
	w.apply(rows)
	return rows, w.st.Clone(), nil
}

func (w *world) Append(
	_ context.Context,
	_ string,
	rows ...ledger.Row,
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.apply(rows)
	return rows, w.st.Clone(), nil
}

func (w *world) State(
	context.Context,
	string,
) (
	ledger.State,
	error,
) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.st.Clone(), nil
}

func (*world) OpenChats(
	context.Context,
) (
	[]string,
	error,
) {
	return []string{threadID}, nil
}

func (*world) CompactingChats(
	context.Context,
) (
	[]string,
	error,
) {
	return nil, nil
}

func (*world) Forget(
	context.Context,
	string,
) error {
	return nil
}

func (*world) Release(
	string,
) {
}

func (w *world) record(
	context.Context,
	string,
) (
	record.Record,
	error,
) {
	return record.Record{ID: threadID, Surface: w.surface, State: w.state}, w.missing
}

func (w *world) deliver(
	ctx context.Context,
	_ string,
	text string,
	requestID string,
	providerID string,
	chosen *selection.Chat,
) (
	submission.Submission,
	error,
) {
	w.delivered = append(w.delivered, ledgerqueue.Message{
		RequestID: requestID, Text: text, Provider: providerID,
		Person: submission.FromPerson(ctx), RetryOf: submission.RetryOf(ctx),
	})
	if w.reason == "" && w.delivers != nil {
		return submission.Submission{}, w.delivers
	}
	message := ledgerprompt.UserMessage{RequestID: requestID, Text: text, Origin: ledgerprompt.OriginCrowbar}
	received, err := ledger.NewRow(ledger.KindUserMessage, "T-"+requestID, "", message)
	if err != nil {
		return submission.Submission{}, err
	}
	w.apply([]ledger.Row{received})
	if w.reason == "" {
		return submission.Submission{RunnerID: "r1"}, nil
	}
	settled, err := ledgerprompt.Settle(w.st, func(ledgerprompt.Prompt) bool { return true }, w.reason)
	w.apply(settled)
	return submission.Submission{}, errors.Join(w.delivers, err)
}

func (w *world) waiting() (
	ids []string,
) {
	for _, message := range w.st.Queue().Waiting() {
		ids = append(ids, message.RequestID)
	}
	return ids
}

func (w *world) hold() ledgerqueue.Hold {
	hold, _ := w.st.Queue().Held()
	return hold
}

func TestSend_WaitsBehindWhatIsBusyAndGoesStraightOtherwise(t *testing.T) {
	tests := []struct {
		name      string
		queued    []string
		prepare   func(w *world)
		delivered int
		waiting   []string
	}{
		{name: "a thread at rest takes it", prepare: func(*world) {}, delivered: 1},
		{name: "a busy thread", prepare: func(w *world) { w.admits = submission.ErrBusy }, waiting: []string{"new"}},
		{name: "a thread that moves", prepare: func(w *world) { w.delivers = submission.ErrMoving }, delivered: 1, waiting: []string{"new"}},
		{name: "a thread that got busy meanwhile", prepare: func(w *world) { w.delivers = submission.ErrBusy }, delivered: 1, waiting: []string{"new"}},
		{name: "a terminal that waits for a person", prepare: func(w *world) { w.atTerminal = true }, waiting: []string{"new"}},
		{name: "a thread that is not there yet", prepare: func(w *world) { w.state = record.StatePending }, waiting: []string{"new"}},
		{name: "others wait already", queued: []string{"q1"}, prepare: func(*world) {}, waiting: []string{"q1", "new"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t, tt.queued...)
			tt.prepare(w)

			_, err := w.queue.Send(t.Context(), threadID, "hi", "new", "", &selection.Chat{Model: "m"})

			require.NoError(t, err)
			assert.Len(t, w.delivered, tt.delivered)
			assert.Equal(t, tt.waiting, w.waiting())
		})
	}
}

func TestSend_GoesPastAQueueThatIsHeld(t *testing.T) {
	w := newWorld(t, "q1")
	require.NoError(t, w.queue.OnBoot(t.Context()))

	sent, err := w.queue.Send(t.Context(), threadID, "hi", "new", "", nil)

	require.NoError(t, err)
	assert.Equal(t, "r1", sent.RunnerID)
	assert.Equal(t, []string{"q1"}, w.waiting())
	assert.Equal(t, ledgerprompt.ReasonDaemonRestart, w.hold().Reason)
}

func TestSend_RefusesWhatItCannotKeep(t *testing.T) {
	gone := errors.New("no such thread")
	tests := []struct {
		name    string
		prepare func(w *world)
		request string
		want    error
	}{
		{"a thread that is gone", func(w *world) { w.missing = gone }, "new", gone},
		{"a thread that cannot be read", func(w *world) { w.admits = gone }, "new", gone},
		{"a send that failed", func(w *world) { w.admits, w.delivers = nil, gone }, "new", gone},
		{"another text under the same request", func(*world) {}, "q1", submission.ErrRequestIDConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t)
			w.admits = submission.ErrBusy
			_, err := w.queue.Send(t.Context(), threadID, "first", "q1", "", nil)
			require.NoError(t, err)
			require.NoError(t, w.queue.OnBoot(t.Context()))
			tt.prepare(w)

			_, err = w.queue.Send(t.Context(), threadID, "second", tt.request, "", nil)

			require.ErrorIs(t, err, tt.want)
			assert.Equal(t, []string{"q1"}, w.waiting())
		})
	}
}
