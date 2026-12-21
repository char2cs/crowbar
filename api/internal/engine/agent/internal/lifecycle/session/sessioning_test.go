package session_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelsession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/sessionfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/session"
)

type fakeAnnouncer struct {
	mu      sync.Mutex
	Rows    []ledger.Row
	Err     error
	Calls   []string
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
	a.Calls = append(a.Calls, threadID+"/"+sessionID+"/"+relayID)
	return a.Rows, a.Err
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
	return a.Rows, a.Err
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

type sessionHarness struct {
	announcer *fakeAnnouncer
	settler   *fakeSettler
	retirer   *sessionfix.FakeRetirer
	ender     *sessionfix.FakeEnder
	Live      table.Table[runlive.RunnerExit]
	sessions  session.ResumeSessions
}

func newSessionHarness(
	t *testing.T,
	kind string,
) (
	h sessionHarness,
) {
	t.Helper()
	h = sessionHarness{
		announcer: &fakeAnnouncer{}, settler: &fakeSettler{}, retirer: &sessionfix.FakeRetirer{}, ender: &sessionfix.FakeEnder{},
		Live: resumefix.LiveWith(t, []model.Runner{{ID: "r1", CurrentChatID: "t1", ProviderID: "codex"}}),
	}
	h.announcer.Rows = markerRows(t, kind)
	h.sessions = session.NewResumeSessions(
		h.announcer, h.settler, h.retirer, h.ender, sessionfix.FailingAgents{}, h.Live, progress.Snapshots(resumefix.FakeSnapshots{}),
	)
	return h
}

func markerRows(
	t *testing.T,
	kind string,
) []ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindMarker, "", "", modelsession.Marker{Kind: kind})
	require.NoError(t, err)
	return []ledger.Row{row}
}

func TestResumeSessionsHandleSessionStart(t *testing.T) {
	runner := model.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "codex"}
	event := canonical.Event{SessionID: "s1", Model: "gpt", Effort: "high"}
	tests := []struct {
		name        string
		marker      string
		wantSettled int
		wantRetired []string
		wantEnded   []string
		wantModel   string
	}{
		{name: "same session just reports the launch", marker: modelsession.MarkerWarning, wantModel: "gpt"},
		{
			name: "a changed session leaves the runner", marker: modelsession.MarkerSessionChanged,
			wantSettled: 1, wantRetired: []string{"t1/r1"}, wantModel: "gpt",
		},
		{
			name: "a conflicting session ends the runner", marker: modelsession.MarkerSessionConflict,
			wantEnded: []string{"r1/" + model.AgentExitDisplaced},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newSessionHarness(t, tc.marker)
			require.NoError(t, h.sessions.HandleSessionStart(context.Background(), runner, event))
			require.Equal(t, tc.wantSettled, h.settler.settled)
			require.Equal(t, tc.wantRetired, h.retirer.Retired)
			require.Equal(t, tc.wantEnded, h.ender.Ended)
			view, _ := h.Live.View("t1")
			require.Equal(t, tc.wantModel, view.Runner.ReportedModel)
		})
	}
}

func TestResumeSessionsHandleSessionStartIgnoresEmptySession(t *testing.T) {
	h := newSessionHarness(t, modelsession.MarkerSessionChanged)
	require.NoError(t, h.sessions.HandleSessionStart(context.Background(), model.Runner{ID: "r1"}, canonical.Event{}))
	require.Empty(t, h.announcer.Calls)
}

func TestResumeSessionsHandleSessionStartClearedAndFailure(t *testing.T) {
	h := newSessionHarness(t, modelsession.MarkerWarning)
	runner := model.Runner{ID: "r1", CurrentChatID: "t1", ProviderID: "codex"}
	require.NoError(t, h.sessions.HandleSessionStart(context.Background(), runner, canonical.Event{SessionID: "s2", Reason: "cleared"}))
	require.Equal(t, []string{"t1/s2"}, h.announcer.cleared)
	h.announcer.Err = errors.New("x")
	require.Error(t, h.sessions.HandleSessionStart(context.Background(), runner, canonical.Event{SessionID: "s3"}))
}

func TestResumeSessionsOrigin(t *testing.T) {
	h := newSessionHarness(t, modelsession.MarkerWarning)
	bind := h.sessions.Origin("t1", "codex", "rl")()
	bind("")
	bind("s9")
	require.Equal(t, []string{"t1/s9/rl"}, h.announcer.Calls)
}
