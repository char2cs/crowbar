package lifecycle_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type fakeAnnouncer struct {
	mu      sync.Mutex
	rows    []ledger.Row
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
	[]ledger.Row,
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
	[]ledger.Row,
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
	decide func(ledger.State) ([]ledger.Row, error),
) {
	s.settled++
	_, _ = decide(ledger.State{})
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
	_ ledger.State,
	_ string,
	_ string,
) (
	[]ledger.Row,
	error,
) {
	return nil, nil
}

type fakeEnder struct {
	ended []string
}

func (e *fakeEnder) EndOffLock(
	_ context.Context,
	runner model.Runner,
	cause string,
) {
	e.ended = append(e.ended, runner.ID+"/"+cause)
}

type failingAgents struct{}

func (failingAgents) HookAgent(
	_ context.Context,
	_ model.Runner,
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
		live: liveWith(t, []model.Runner{{ID: "r1", CurrentChatID: "t1", ProviderID: "codex"}}),
	}
	h.announcer.rows = markerRows(t, kind)
	h.sessions = lifecycle.NewResumeSessions(
		h.announcer, h.settler, h.retirer, h.ender, failingAgents{}, h.live, thread.LiveSnapshots(fakeSnapshots{}),
	)
	return h
}

func markerRows(
	t *testing.T,
	kind string,
) []ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindMarker, "", "", ledger.Marker{Kind: kind})
	require.NoError(t, err)
	return []ledger.Row{row}
}

func TestResumeSessionsHandleSessionStart(t *testing.T) {
	runner := model.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "codex"}
	event := model.CanonicalEvent{SessionID: "s1", Model: "gpt", Effort: "high"}
	tests := []struct {
		name        string
		marker      string
		wantSettled int
		wantRetired []string
		wantEnded   []string
		wantModel   string
	}{
		{name: "same session just reports the launch", marker: ledger.MarkerWarning, wantModel: "gpt"},
		{
			name: "a changed session leaves the runner", marker: ledger.MarkerSessionChanged,
			wantSettled: 1, wantRetired: []string{"t1/r1"}, wantModel: "gpt",
		},
		{
			name: "a conflicting session ends the runner", marker: ledger.MarkerSessionConflict,
			wantEnded: []string{"r1/" + domain.AgentExitDisplaced},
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
	h := newSessionHarness(t, ledger.MarkerSessionChanged)
	require.NoError(t, h.sessions.HandleSessionStart(context.Background(), model.Runner{ID: "r1"}, model.CanonicalEvent{}))
	require.Empty(t, h.announcer.calls)
}

func TestResumeSessionsHandleSessionStartClearedAndFailure(t *testing.T) {
	h := newSessionHarness(t, ledger.MarkerWarning)
	runner := model.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "codex"}
	require.NoError(t, h.sessions.HandleSessionStart(context.Background(), runner, model.CanonicalEvent{SessionID: "s2", Reason: "cleared"}))
	require.Equal(t, []string{"t1/s2"}, h.announcer.cleared)
	h.announcer.err = errors.New("x")
	require.Error(t, h.sessions.HandleSessionStart(context.Background(), runner, model.CanonicalEvent{SessionID: "s3"}))
}

func TestResumeSessionsOrigin(t *testing.T) {
	h := newSessionHarness(t, ledger.MarkerWarning)
	bind := h.sessions.Origin("t1", "codex", "rl")()
	bind("")
	bind("s9")
	require.Equal(t, []string{"t1/s9/rl"}, h.announcer.calls)
}
