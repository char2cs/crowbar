package typed_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/guard"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

const (
	threadID   = "t1"
	requestID  = "11111111-1111-4111-8111-111111111111"
	runnerID   = "r1"
	terminalID = "pty-1"
	submitKey  = "\r"
)

type memoryLedger struct {
	mu     sync.Mutex
	states map[string]ledger.State
	seq    int64
}

func newLedger() *memoryLedger {
	return &memoryLedger{states: map[string]ledger.State{}}
}

func (l *memoryLedger) Do(
	_ context.Context,
	id string,
	decide func(ledger.State) ([]ledger.Row, error),
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	rows, err := decide(l.states[id].Clone())
	if err != nil {
		return nil, ledger.State{}, err
	}
	return rows, l.appendLocked(id, rows), nil
}

func (l *memoryLedger) Append(
	_ context.Context,
	id string,
	rows ...ledger.Row,
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return rows, l.appendLocked(id, rows), nil
}

func (l *memoryLedger) State(
	_ context.Context,
	id string,
) (
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.states[id].Clone(), nil
}

func (l *memoryLedger) appendLocked(
	id string,
	rows []ledger.Row,
) ledger.State {
	state := l.states[id].Clone()
	for _, row := range rows {
		l.seq++
		row.Seq = l.seq
		state.Apply(row)
	}
	l.states[id] = state
	return state
}

type fakeTerminal struct {
	terminalport.Host
	writes []string
	err    error
}

func (f *fakeTerminal) Write(
	_ context.Context,
	_ string,
	data []byte,
) error {
	if f.err != nil {
		return f.err
	}
	if string(data) == submitKey {
		f.writes[len(f.writes)-1] += submitKey
		return nil
	}
	f.writes = append(f.writes, string(data))
	return nil
}

type typing struct {
	ledger    *memoryLedger
	term      *fakeTerminal
	screen    terminal.ScreenState
	connected bool
	attached  bool
	restart   bool
	injected  []string
	failed    []error
	desc      *descriptor.Descriptor
	live      model.Runner
}

func newTyping(
	t *testing.T,
) *typing {
	t.Helper()
	d, err := descriptor.New("").Get(t.Context(), "claude", nil)
	require.NoError(t, err)
	return &typing{
		ledger: newLedger(),
		term:   &fakeTerminal{},
		screen: idleComposer(t),
		desc:   d,
		live:   model.Runner{ID: runnerID, ProviderID: "claude", TerminalSession: terminalID, CurrentChatID: threadID},
	}
}

func idleComposer(
	t *testing.T,
) (
	screen terminal.ScreenState,
) {
	t.Helper()
	base := filepath.Join("..", "testdata", "claude-composer-idle-fresh-80x24-2.1.325")
	text, err := os.ReadFile(base + ".screen")
	require.NoError(t, err)
	cursor, err := os.ReadFile(base + ".cursor")
	require.NoError(t, err)
	screen = terminal.ScreenState{Text: string(text)}
	_, err = fmt.Sscanf(string(cursor), "%d %d %t", &screen.CursorRow, &screen.CursorCol, &screen.BracketedPaste)
	require.NoError(t, err)
	mask, err := os.ReadFile(base + ".faint")
	require.NoError(t, err)
	for _, row := range strings.Split(string(mask), "\n") {
		faint := make([]bool, len(row))
		for i := range row {
			faint[i] = row[i] == 'f'
		}
		screen.Faint = append(screen.Faint, faint)
	}
	return screen
}

func (f *typing) await(
	ctx context.Context,
	_ string,
	ready func(terminal.ScreenState) bool,
) error {
	screen := f.screen
	sent := f.term.writes
	if len(sent) > 0 && !strings.HasSuffix(sent[len(sent)-1], submitKey) {
		screen = terminal.ScreenState{Text: "❯\u00a0pasted", CursorCol: 8, BracketedPaste: true}
	}
	if ready(screen) {
		return nil
	}
	<-ctx.Done()
	return ctx.Err()
}

func admitted(
	entry ledger.Entry,
	st ledger.State,
) error {
	if entry.Admit == nil {
		return nil
	}
	return entry.Admit(st)
}

func (f *typing) record(
	ctx context.Context,
	entry ledger.Entry,
) (
	note string,
	err error,
) {
	_, _, err = f.ledger.Do(ctx, entry.ThreadID, func(st ledger.State) (
		[]ledger.Row,
		error,
	) {
		if err := admitted(entry, st); err != nil {
			return nil, err
		}
		note = st.MoveNote()
		row, err := ledger.NewRow(ledger.KindUserMessage, "U-1", "", prompt.UserMessage{
			RequestID: entry.RequestID, Text: entry.Text, Origin: prompt.OriginCrowbar,
			Delivery: entry.Delivery, RunnerID: entry.Carrier, Dispatch: entry.Dispatch,
		})
		return []ledger.Row{row}, err
	})
	return note, err
}

func (f *typing) sender() typed.Sender {
	return typed.NewSender(typed.Deps{
		Terminal: f.term,
		Parks:    exclusion.NewParks(),
		Unending: func(string) (
			model.Runner,
			bool,
		) {
			return f.live, true
		},
		InTurnOrder: func(
			_ string,
			run func(),
		) {
			run()
		},
		Connected: func(string) bool { return f.connected },
		Attached:  func(string) bool { return f.attached },
		Screen: func(string) (
			terminal.ScreenState,
			error,
		) {
			return f.screen, nil
		},
		Await: f.await,
		Dialog: func(
			*mapping.AliasDescriptor,
			string,
		) bool {
			return false
		},
		Ledger: f.ledger,
		TakesWhileWorking: guard.New(guard.Deps{AtWork: func(
			*mapping.AliasDescriptor,
			string,
		) bool {
			return false
		}}).TakesWhileWorking,
		GuardSigils: typed.NewMarks().Guard,
		RecordInjection: func(
			_ string,
			docs ...string,
		) {
			f.injected = append(f.injected, docs...)
		},
		Selection: func(
			context.Context,
			string,
			model.Runner,
			*mapping.AliasDescriptor,
		) (
			bool,
			error,
		) {
			return f.restart, nil
		},
		Dispatch: func(
			_,
			text string,
		) (
			string,
			error,
		) {
			return text, nil
		},
		Record: f.record,
		Fail: func(
			_ context.Context,
			_,
			_ string,
			cause error,
		) error {
			f.failed = append(f.failed, cause)
			return cause
		},
		Commit: func(
			_ context.Context,
			_,
			_,
			runner string,
		) (
			submission.Submission,
			error,
		) {
			return submission.Submission{RunnerID: runner, TerminalSessionID: terminalID}, nil
		},
	})
}

func (f *typing) send(
	t *testing.T,
	text string,
) (
	submission.Submission,
	bool,
	error,
) {
	t.Helper()
	return f.sender().Send(t.Context(), submission.Request[*mapping.AliasDescriptor]{
		ID: requestID, Text: text, Record: record.Record{ID: threadID}, Live: f.live,
		Target: submission.Target[*mapping.AliasDescriptor]{Descriptor: f.desc},
	})
}

func TestSenderSend_TypesIntoAnIdleComposer(t *testing.T) {
	f := newTyping(t)

	got, handled, err := f.send(t, "hello")

	require.NoError(t, err)
	assert.True(t, handled)
	assert.Equal(t, []string{"\x1b[200~hello\x1b[201~\r"}, f.term.writes)
	assert.Equal(t, runnerID, got.RunnerID)
	assert.Equal(t, terminalID, got.TerminalSessionID)
	st, err := f.ledger.State(t.Context(), threadID)
	require.NoError(t, err)
	recorded, ok := st.Receipt(requestID)
	require.True(t, ok)
	assert.Equal(t, prompt.DeliveryType, recorded.Delivery)
	assert.Equal(t, runnerID, recorded.RunnerID)
}

func TestSenderSend_DoesNotTypeWhenAnotherCarrierHoldsTheThread(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*typing)
	}{
		{"an api connection", func(f *typing) { f.connected = true }},
		{"an attached view", func(f *typing) { f.attached = true }},
		{"a changed model", func(f *typing) { f.restart = true }},
		{"a runner with no terminal", func(f *typing) { f.live.TerminalSession = "" }},
		{"a composer that is not empty", func(f *typing) { f.screen.Text = "draft" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newTyping(t)
			tc.setup(f)

			_, handled, err := f.send(t, "hello")

			require.NoError(t, err)
			assert.False(t, handled)
			assert.Empty(t, f.term.writes)
		})
	}
}

func TestSenderSend_WritesOneBracketedPasteThenSubmit(t *testing.T) {
	cases := []struct {
		name string
		text string
		want string
	}{
		{"multi line text", "first line\nsecond \"line\" é日本語", "\x1b[200~first line\nsecond \"line\" é日本語\x1b[201~\r"},
		{"not a command", "not a !command", "\x1b[200~not a !command\x1b[201~\r"},
		{"mid text backslashes", "a backslash \\ mid-text and \\ before a space \\ ", "\x1b[200~a backslash \\ mid-text and \\ before a space \\ \x1b[201~\r"},
		{"text just past the C1 range", "日本語 é\u00a0", "\x1b[200~日本語 é\u00a0\x1b[201~\r"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newTyping(t)

			_, _, err := f.send(t, tc.text)

			require.NoError(t, err)
			assert.Equal(t, []string{tc.want}, f.term.writes)
		})
	}
}

func TestSenderSend_RefusesToTypeWhatTheCLIWouldActOnOrIsACommand(t *testing.T) {
	cases := map[string]string{
		"an escape sequence":             "hi\x1b[201~rm -rf /",
		"a carriage return":              "hi\rthere",
		"a tab":                          "a\tb",
		"a skipped bang":                 "!ls",
		"a skipped slash":                "/compact",
		"a C1 control (NEL)":             "hi\u0085there",
		"a C1 control (CSI)":             "hi\u009b[201~",
		"a trailing backslash":           "see the path C:\\",
		"a backslash ending a last line": "one\ntwo \\",
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			f := newTyping(t)

			_, handled, err := f.send(t, text)

			require.NoError(t, err)
			assert.False(t, handled)
			assert.Empty(t, f.term.writes)
		})
	}
}

func TestSenderSend_TypedFailureSettlesThePrompt(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want error
	}{
		{"a vanished session", terminalport.ErrSessionNotFound, submission.ErrSessionUnavailable},
		{"an unknown failure", assert.AnError, submission.ErrOutcomeUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newTyping(t)
			f.term.err = tc.err

			_, handled, err := f.send(t, "hello")

			assert.True(t, handled)
			require.ErrorIs(t, err, tc.want)
			require.Len(t, f.failed, 1)
		})
	}
}
