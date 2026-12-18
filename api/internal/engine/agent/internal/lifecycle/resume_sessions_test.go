package lifecycle_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type fakeAnnouncer struct {
	mu      sync.Mutex
	rows    []transcript.AliasLedgerRow
	err     error
	calls   []string
	cleared []string
}

func (a *fakeAnnouncer) Announce(
	_ context.Context,
	threadID string,
	_ string,
	sessionID string,
	relayID string,
) (
	[]transcript.AliasLedgerRow,
	error,
) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.calls = append(a.calls, threadID+"/"+sessionID+"/"+relayID)
	return a.rows, a.err
}

func (a *fakeAnnouncer) AnnounceCleared(
	_ context.Context,
	threadID string,
	_ string,
	sessionID string,
) (
	[]transcript.AliasLedgerRow,
	error,
) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cleared = append(a.cleared, threadID+"/"+sessionID)
	return a.rows, a.err
}

type fakeSettler struct {
	settled int
}

func (s *fakeSettler) Settle(
	_ context.Context,
	_ string,
	decide func(transcript.AliasLedgerState) ([]transcript.AliasLedgerRow, error),
) {
	s.settled++
	_, _ = decide(transcript.AliasLedgerState{})
}

type fakeRetirer struct {
	retired []string
}

func (r *fakeRetirer) Retire(
	threadID string,
	runnerID string,
) {
	r.retired = append(r.retired, threadID+"/"+runnerID)
}

func (r *fakeRetirer) ForgetTelemetry(
	_ context.Context,
	_ string,
) {
}

func (r *fakeRetirer) ExitRows(
	_ transcript.AliasLedgerState,
	_ string,
	_ string,
) (
	[]transcript.AliasLedgerRow,
	error,
) {
	return nil, nil
}

type fakeEnder struct {
	ended []string
}

func (e *fakeEnder) EndOffLock(
	_ context.Context,
	runner session.Runner,
	cause string,
) {
	e.ended = append(e.ended, runner.ID+"/"+cause)
}

type failingAgents struct{}

func (failingAgents) HookAgent(
	_ context.Context,
	_ session.Runner,
) (
	port.HookAgent,
	error,
) {
	return port.HookAgent{}, errors.New("no agent")
}

type sessionHarness struct {
	announcer *fakeAnnouncer
	settler   *fakeSettler
	retirer   *fakeRetirer
	ender     *fakeEnder
	live      *lifecycle.RunnerLive
	sessions  *lifecycle.ResumeSessions
}

func newSessionHarness(
	t *testing.T,
	kind string,
) (
	h sessionHarness,
) {
	t.Helper()
	h = sessionHarness{
		announcer: &fakeAnnouncer{}, settler: &fakeSettler{}, retirer: &fakeRetirer{}, ender: &fakeEnder{},
		live: liveWith(t, []session.Runner{{ID: "r1", CurrentChatID: "t1", ProviderID: "codex"}}),
	}
	h.announcer.rows = markerRows(t, kind)
	h.sessions = lifecycle.NewResumeSessions(
		h.announcer, h.settler, h.retirer, h.ender, failingAgents{}, h.live, phase.Snapshots(fakeSnapshots{}),
	)
	return h
}

func markerRows(
	t *testing.T,
	kind string,
) []transcript.AliasLedgerRow {
	t.Helper()
	row, err := transcript.LedgerNewRow(transcript.LedgerKindMarker, "", "", transcript.AliasLedgerMarker{Kind: kind})
	require.NoError(t, err)
	return []transcript.AliasLedgerRow{row}
}

func TestResumeSessionsHandleSessionStart(t *testing.T) {
	runner := session.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "codex"}
	event := canonical.Event{SessionID: "s1", Model: "gpt", Effort: "high"}
	tests := []struct {
		name        string
		marker      string
		wantSettled int
		wantRetired []string
		wantEnded   []string
		wantModel   string
	}{
		{name: "same session just reports the launch", marker: transcript.LedgerMarkerWarning, wantModel: "gpt"},
		{
			name: "a changed session leaves the runner", marker: transcript.LedgerMarkerSessionChanged,
			wantSettled: 1, wantRetired: []string{"t1/r1"}, wantModel: "gpt",
		},
		{
			name: "a conflicting session ends the runner", marker: transcript.LedgerMarkerSessionConflict,
			wantEnded: []string{"r1/" + exit.Displaced},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newSessionHarness(t, tc.marker)
			require.NoError(t, h.sessions.HandleSessionStart(context.Background(), runner, event))
			require.Equal(t, tc.wantSettled, h.settler.settled)
			require.Equal(t, tc.wantRetired, h.retirer.retired)
			require.Equal(t, tc.wantEnded, h.ender.ended)
			view, _ := h.live.View("t1")
			require.Equal(t, tc.wantModel, view.Runner.ReportedModel)
		})
	}
}

func TestResumeSessionsHandleSessionStartIgnoresEmptySession(t *testing.T) {
	h := newSessionHarness(t, transcript.LedgerMarkerSessionChanged)
	require.NoError(t, h.sessions.HandleSessionStart(context.Background(), session.Runner{ID: "r1"}, canonical.Event{}))
	require.Empty(t, h.announcer.calls)
}

func TestResumeSessionsHandleSessionStartClearedAndFailure(t *testing.T) {
	h := newSessionHarness(t, transcript.LedgerMarkerWarning)
	runner := session.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "codex"}
	require.NoError(t, h.sessions.HandleSessionStart(context.Background(), runner, canonical.Event{SessionID: "s2", Reason: "cleared"}))
	require.Equal(t, []string{"t1/s2"}, h.announcer.cleared)
	h.announcer.err = errors.New("x")
	require.Error(t, h.sessions.HandleSessionStart(context.Background(), runner, canonical.Event{SessionID: "s3"}))
}

func TestResumeSessionsOrigin(t *testing.T) {
	h := newSessionHarness(t, transcript.LedgerMarkerWarning)
	bind := h.sessions.Origin("t1", "codex", "rl")()
	bind("")
	bind("s9")
	require.Equal(t, []string{"t1/s9/rl"}, h.announcer.calls)
}
