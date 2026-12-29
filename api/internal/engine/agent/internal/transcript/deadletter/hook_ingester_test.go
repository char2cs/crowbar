package deadletter_test

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
	deadletterport "github.com/char2cs/crowbar/api/internal/engine/agent/port/deadletter"
	hookport "github.com/char2cs/crowbar/api/internal/engine/agent/port/hook"
)

const (
	reasonUnknownChat  = "unknown_chat"
	reasonForeign      = "foreign_conversation"
	reasonNotRecorded  = "not_recorded"
	reasonUnmappable   = "unmappable"
	reasonNoDescriptor = "no_descriptor"
	reasonWriteFailed  = "write_failed"
	reasonSenderGone   = "sender_gone"
	reasonUnknownRun   = "unknown_runner"
)

type fakeRunners struct {
	mu       sync.Mutex
	byID     map[string]model.Runner
	recorded map[string]model.Runner
}

func (r *fakeRunners) RecordedRunner(
	_ context.Context,
	id string,
) (
	runner model.Runner,
	ok bool,
	err error,
) {
	runner, ok = r.recorded[id]
	return runner, ok, nil
}

func (r *fakeRunners) RunnerByID(
	id string,
) (
	model.Runner,
	bool,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	runner, ok := r.byID[id]
	return runner, ok
}

func (r *fakeRunners) remove(
	id string,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.byID, id)
}

type fakeHookAgents struct {
	parser   ScriptedParser
	Err      error
	resolved chan struct{}
}

func (d *fakeHookAgents) HookAgent(
	context.Context,
	model.Runner,
) (
	port.HookAgent,
	error,
) {
	if d.resolved != nil {
		d.resolved <- struct{}{}
	}
	return port.HookAgent{Parser: d.parser}, d.Err
}

type dispatched struct {
	Runner  model.Runner
	Ev      canonical.Event
	Channel model.Channel
}

type givenAnswer string

func (a givenAnswer) Await(
	context.Context,
) (
	[]byte,
	error,
) {
	return []byte(a), nil
}

type fakeTurns struct {
	dispatched        []dispatched
	marked            []modelledger.Row
	RecordedTelemetry int
	reply             []byte
	held              answer.Waiter
	Err               error
	during            func()
}

func (t *fakeTurns) RecordTelemetry(
	context.Context,
	model.Runner,
	port.HookAgent,
	[]byte,
	model.Channel,
) error {
	t.RecordedTelemetry++
	return t.Err
}

func (t *fakeTurns) Mark(
	_ context.Context,
	_ model.Runner,
	row modelledger.Row,
) error {
	if t.Err != nil {
		return t.Err
	}
	t.marked = append(t.marked, row)
	return nil
}

func (t *fakeTurns) Dispatch(
	_ context.Context,
	runner model.Runner,
	_ port.HookAgent,
	ev canonical.Event,
	_ []byte,
	channel model.Channel,
) (
	reply []byte,
	held answer.Waiter,
	err error,
) {
	t.dispatched = append(t.dispatched, dispatched{Runner: runner, Ev: ev, Channel: channel})
	if t.during != nil {
		t.during()
	}
	return t.reply, t.held, t.Err
}

type recordingLetters struct {
	letters     []deadletterport.Letter
	failLetters error
}

func (l *recordingLetters) DeadLetterCount(
	_ context.Context,
	reasons ...string,
) (
	n int,
	err error,
) {
	for _, letter := range l.letters {
		if ContainsReason(reasons, letter.Reason) {
			n++
		}
	}
	return n, nil
}

func (l *recordingLetters) DeadLetter(
	_ context.Context,
	letter deadletterport.Letter,
) error {
	if l.failLetters != nil {
		return l.failLetters
	}
	l.letters = append(l.letters, letter)
	return nil
}

type hookFixture struct {
	runners *fakeRunners
	agents  *fakeHookAgents
	Turns   *fakeTurns
	letters *recordingLetters
	locks   exclusion.Locks
	hook    deadletter.IngestHook
}

func newHookFixture() (
	f hookFixture,
) {
	f = hookFixture{
		runners: &fakeRunners{byID: map[string]model.Runner{
			"runner-1": {ID: "runner-1", ProviderID: "p", CurrentChatID: "chat-1"},
		}},
		agents:  &fakeHookAgents{},
		Turns:   &fakeTurns{},
		letters: &recordingLetters{},
		locks:   exclusion.NewLocks(),
	}
	f.hook = deadletter.NewIngestHook(deadletter.IngestHookDeps{
		Runners: f.runners, Agents: f.agents, Turns: f.Turns, DeadLetters: f.letters, Locks: f.locks,
	})
	return f
}

func (f hookFixture) Hold(
	t *testing.T,
) func() {
	t.Helper()
	unlock, err := f.locks.Lock(t.Context(), "chat-1")
	require.NoError(t, err)
	return unlock
}

func isClosed(
	ch <-chan struct{},
) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

type lockProbe struct {
	held bool
}

func (f hookFixture) probeLock(
	acquired chan struct{},
	probe *lockProbe,
) func() {
	return func() {
		go f.contend(acquired)
		synctest.Wait()
		probe.held = !isClosed(acquired)
	}
}

func (f hookFixture) contend(
	acquired chan struct{},
) {
	unlock, err := f.locks.Lock(context.Background(), "chat-1")
	if err == nil {
		unlock()
	}
	close(acquired)
}

func (f hookFixture) reasons() (
	out []string,
) {
	out = []string{}
	for _, letter := range f.letters.letters {
		out = append(out, letter.Reason)
	}
	return out
}

func (f hookFixture) send(
	ctx context.Context,
	event string,
) (
	deadletter.IngestReply,
	error,
) {
	return f.hook.Hook(ctx, "runner-1", "p", event, []byte(`{}`), model.ChannelHooks)
}

func TestIngestHook_ARunnerWhoseChatWasErasedIsNotFoundAndNotDeadLettered(
	t *testing.T,
) {
	f := newHookFixture()

	_, err := f.hook.Hook(t.Context(), "runner-gone", "p", "session_end", []byte(`{}`), model.ChannelHooks)

	require.ErrorIs(t, err, deadletter.ErrUnknownRunner)
	require.ErrorIs(t, err, problem.ErrNotFound)
	assert.Empty(t, f.letters.letters)
	assert.Empty(t, f.Turns.dispatched)
}

func TestIngestHook_UnmappablePayloadRecordsAMarkerAndIsRefused(
	t *testing.T,
) {
	f := newHookFixture()
	f.agents.parser.Err = fmt.Errorf("message: %w", errors.New("a required field is missing"))

	_, err := f.send(t.Context(), "user_prompt")

	require.ErrorIs(t, err, deadletter.ErrUnmappable)
	require.ErrorIs(t, err, problem.ErrUnprocessable)
	require.Len(t, f.Turns.marked, 1, "one marker on the runner's chat")
	marker, decodeErr := modelledger.DecodeBody[session.Marker](f.Turns.marked[0])
	require.NoError(t, decodeErr)
	assert.Equal(t, ledgermarker.DeadLetter, marker.Kind)
	assert.Equal(t, "user_prompt: "+f.agents.parser.Err.Error(), marker.Detail)
	assert.Equal(t, []string{reasonUnmappable}, f.reasons())
	assert.Empty(t, f.Turns.dispatched)
}

func TestIngestHook_ForeignConversationIsAcknowledgedAndDeadLettered(
	t *testing.T,
) {
	for name, foreign := range map[string]func(f hookFixture){
		"refused by the descriptor": func(
			f hookFixture,
		) {
			f.agents.parser.Err = deadletter.ErrForeignConversation
		},
		"another session of the chat's CLI": func(
			f hookFixture,
		) {
			f.Turns.Err = fmt.Errorf("names another session: %w", deadletter.ErrForeignConversation)
		},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := newHookFixture()
			foreign(f)

			reply, err := f.send(t.Context(), "tool_pre")

			require.NoError(t, err, "the CLI's own internal work is not an error to it")
			assert.Equal(t, deadletter.IngestReply{}, reply)
			assert.Equal(t, []string{reasonForeign}, f.reasons())
			assert.Equal(t, "chat-1", f.letters.letters[0].ChatID)
		})
	}
}

func TestIngestHook_AnAskIsHandedTheDeliveryThatHoldsIt(
	t *testing.T,
) {
	f := newHookFixture()
	f.agents.parser.Parsed = canonical.Event{Kind: canonical.HookPermission}
	f.Turns.held = givenAnswer("choice-1")

	reply, err := f.hook.Hook(t.Context(), "runner-1", "p", "permission", []byte(`{}`), model.ChannelAPI)

	require.NoError(t, err)
	assert.Equal(t, deadletter.IngestReply{Held: givenAnswer("choice-1")}, reply)
	require.Len(t, f.Turns.dispatched, 1)
	assert.Equal(t, model.ChannelAPI, f.Turns.dispatched[0].Channel)
	f.Hold(t)()
}

func TestIngestHook_DispatchRunsUnderTheChatsLock(
	t *testing.T,
) {
	synctest.Test(t, func(
		t *testing.T,
	) {
		f := newHookFixture()
		f.Turns.reply = []byte("reply")
		acquired := make(chan struct{})
		probe := &lockProbe{}
		f.Turns.during = f.probeLock(acquired, probe)

		reply, err := f.send(t.Context(), "turn_stop")

		require.NoError(t, err)
		assert.True(t, probe.held, "nothing else holds the chat while a hook records")
		<-acquired
		assert.Equal(t, deadletter.IngestReply{Body: []byte("reply")}, reply)
		assert.Empty(t, f.letters.letters, "a placed hook is no dead letter")
	})
}

func TestIngestHook_ASenderThatGivesUpWaitingForTheChatIsDeadLettered(
	t *testing.T,
) {
	synctest.Test(t, func(
		t *testing.T,
	) {
		f := newHookFixture()
		unlock := f.Hold(t)
		defer unlock()
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan error, 1)
		go func() {
			_, err := f.send(ctx, "tool_pre")
			done <- err
		}()
		synctest.Wait()

		cancel()

		require.ErrorIs(t, <-done, context.Canceled)
		assert.Empty(t, f.Turns.dispatched)
		assert.Equal(t, []string{reasonSenderGone}, f.reasons())
	})
}

func TestIngestHook_ARunnerThatExitedWhileItsHookWaitedStillTakesIt(
	t *testing.T,
) {
	f := newHookFixture()
	f.agents.resolved = make(chan struct{})
	unlock := f.Hold(t)
	done := make(chan error, 1)
	go func() {
		_, err := f.send(t.Context(), "turn_stop")
		done <- err
	}()
	<-f.agents.resolved
	f.runners.remove("runner-1")
	unlock()

	require.NoError(t, <-done)
	require.Len(t, f.Turns.dispatched, 1)
	assert.Equal(t, "chat-1", f.Turns.dispatched[0].Runner.CurrentChatID)
	assert.Empty(t, f.letters.letters)
}

func TestIngestHook_AnExitedRunnerItsChatsLedgerStartedTakesItsHooks(
	t *testing.T,
) {
	f := newHookFixture()
	f.runners.recorded = map[string]model.Runner{"runner-0": {ID: "runner-0", CurrentChatID: "chat-1"}}

	_, err := f.hook.Hook(t.Context(), "runner-0", "p", "turn_stop", []byte(`{}`), model.ChannelHooks)

	require.NoError(t, err)
	require.Len(t, f.Turns.dispatched, 1)
	assert.Equal(t, "runner-0", f.Turns.dispatched[0].Runner.ID)
	assert.Empty(t, f.letters.letters)
}

func TestIngestHook_DeclaredFiltersAreAcknowledgedWithNoRecord(
	t *testing.T,
) {
	f := newHookFixture()
	f.agents.parser.Err = fmt.Errorf("when: %w", deadletter.ErrHookVariantMismatch)

	reply, err := f.send(t.Context(), "idle")

	require.NoError(t, err)
	assert.Equal(t, deadletter.IngestReply{}, reply)
	assert.Empty(t, f.letters.letters)
	assert.Empty(t, f.Turns.dispatched)
}

func TestIngestHook_ASenderThatGaveUpBeforeItsDescriptorResolvedIsSenderGone(
	t *testing.T,
) {
	f := newHookFixture()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	f.agents.Err = fmt.Errorf("worktree dir: %w", ctx.Err())

	_, err := f.send(ctx, "message_delta")

	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, []string{reasonSenderGone}, f.reasons())
}

func TestIngestHook_AHookThatCouldNotBeRecordedIsRefusedAndDeadLettered(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		set    func(f hookFixture)
		reason string
		want   error
	}{
		"its descriptor cannot be resolved": {
			set: func(
				f hookFixture,
			) {
				f.agents.Err = errors.New("no descriptor")
			},
			reason: reasonNoDescriptor,
		},
		"its chat is gone": {
			set: func(
				f hookFixture,
			) {
				f.Turns.Err = fmt.Errorf("chat: %w", problem.ErrNotFound)
			},
			reason: reasonUnknownChat, want: problem.ErrNotFound,
		},
		"its rows did not commit": {
			set: func(
				f hookFixture,
			) {
				f.Turns.Err = errors.New("ledger write failed")
			},
			reason: reasonWriteFailed,
		},
		"its telemetry cannot be parsed": {
			set: func(
				f hookFixture,
			) {
				f.Turns.Err = fmt.Errorf("telemetry: %w", problem.ErrUnprocessable)
			},
			reason: reasonUnmappable, want: deadletter.ErrUnmappable,
		},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := newHookFixture()
			tc.set(f)

			_, err := f.send(t.Context(), "tool_pre")

			require.Error(t, err)
			require.ErrorIs(t, err, cmp.Or(tc.want, err))
			assert.Equal(t, []string{tc.reason}, f.reasons())
		})
	}
}

func TestIngestHook_TelemetryIsRecordedUnderTheChatsLockWithoutParsing(
	t *testing.T,
) {
	f := newHookFixture()
	f.agents.parser.Err = errors.New("telemetry is never parsed as a hook")

	reply, err := f.send(t.Context(), canonical.HookTelemetry)

	require.NoError(t, err)
	assert.Equal(t, deadletter.IngestReply{}, reply)
	assert.Equal(t, 1, f.Turns.RecordedTelemetry)
	assert.Empty(t, f.letters.letters)
}

func TestIngestHook_AnAcknowledgedHookIsDeadLetteredOrRefused(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		set    func(f hookFixture)
		reason string
	}{
		"foreign to the chat": {
			set: func(
				f hookFixture,
			) {
				f.agents.parser.Err = deadletter.ErrForeignConversation
			},
			reason: reasonForeign,
		},
		"recorded nowhere by design": {
			set: func(
				f hookFixture,
			) {
				f.Turns.Err = fmt.Errorf("unhandled: %w", hookport.ErrNotRecorded)
			},
			reason: reasonNotRecorded,
		},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := newHookFixture()
			tc.set(f)
			_, err := f.send(t.Context(), "user_prompt")
			require.NoError(t, err)
			assert.Equal(t, []string{tc.reason}, f.reasons())

			f.letters.failLetters = errors.New("disk full")
			_, err = f.send(t.Context(), "user_prompt")
			require.Error(t, err, "nothing kept, so nothing is acknowledged")
		})
	}
}

func TestIngestHook_AnUnmappableHookOfAChatGoneMarksNothing(
	t *testing.T,
) {
	f := newHookFixture()
	f.agents.parser.Err = errors.New("a required field is missing")
	f.Turns.Err = fmt.Errorf("chat: %w", problem.ErrNotFound)

	_, err := f.send(t.Context(), "user_prompt")

	require.ErrorIs(t, err, problem.ErrNotFound)
	assert.Empty(t, f.Turns.marked, "a purged chat gets no marker")
	assert.Equal(t, []string{reasonUnknownChat}, f.reasons())
}

func BenchmarkIngestHook_AToolLoop(
	b *testing.B,
) {
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	b.Cleanup(func() { slog.SetDefault(previous) })
	f := newHookFixture()
	ctx := b.Context()
	if _, err := f.send(ctx, canonical.HookSessionStart); err != nil {
		b.Fatal(err)
	}
	events := [...]string{canonical.HookToolPre, canonical.HookToolPost}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		f.Turns.dispatched = f.Turns.dispatched[:0]
		if _, err := f.send(ctx, events[i%len(events)]); err != nil {
			b.Fatal(err)
		}
	}
}

type ScriptedParser struct {
	Parsed canonical.Event
	Err    error
}

func (p ScriptedParser) ParseHook(
	string,
	[]byte,
	model.Channel,
) (
	canonical.Event,
	error,
) {
	return p.Parsed, p.Err
}

func ContainsReason(
	reasons []string,
	reason string,
) bool {
	for _, candidate := range reasons {
		if candidate == reason {
			return true
		}
	}
	return false
}
