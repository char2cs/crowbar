package world

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	modelsession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/stretchr/testify/require"
)

const (
	ThreadID  = "t1"
	RequestA  = "11111111-1111-4111-8111-111111111111"
	requestB  = "22222222-2222-4222-8222-222222222222"
	RunnerOne = "r1"
	Session   = "pty-1"
)

type World struct {
	Prompt     *prompt.Prompt
	Ledger     *fixture.Ledger
	Records    *fixture.Records
	Live       *table.Table[struct{}]
	API        *API
	Term       *fixture.Terminal
	Screens    *Screens
	Spawner    *Spawner
	Displacer  *Displacer
	Losses     *Losses
	Endings    *Endings
	Handoffs   *Handoffs
	Agents     *Agents
	Attached   Attached
	Injections *injection.Registry
	Home       string
	Interrupts *Interrupts
	Offers     *Offers
	Providers  *Providers
}

func descriptorOf(
	t *testing.T,
	id string,
) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New("").Get(t.Context(), id, nil)
	require.NoError(t, err)
	return d
}

func New(
	t *testing.T,
	provider string,
) (
	w *World,
) {
	t.Helper()
	live := table.NewTable[struct{}]()
	parks := hold.NewParks()
	w = &World{
		Ledger:     fixture.NewLedger(),
		Records:    fixture.NewRecords(map[string]threadrecord.Record{ThreadID: {ID: ThreadID, ProviderID: provider}}),
		Live:       live,
		API:        &API{Links: map[string]bool{}},
		Term:       &fixture.Terminal{},
		Screens:    &Screens{},
		Spawner:    &Spawner{Live: live, Session: "pty-2"},
		Displacer:  &Displacer{Live: live},
		Losses:     &Losses{},
		Endings:    &Endings{},
		Handoffs:   &Handoffs{Conversation: "earlier talk"},
		Attached:   Attached{},
		Injections: injection.NewRegistry(),
		Home:       t.TempDir(),
		Interrupts: &Interrupts{},
		Offers:     &Offers{},
		Providers:  &Providers{},
		Agents: &Agents{ByProvider: map[string]*descriptor.Descriptor{
			"claude": descriptorOf(t, "claude"),
			"codex":  descriptorOf(t, "codex"),
			"hermes": descriptorOf(t, "hermes"),
		}},
	}
	w.Spawner.API = w.API
	require.NoError(t, live.Add(modelsession.Runner{
		ID: RunnerOne, ProviderID: provider, CurrentChatID: ThreadID, TerminalSession: Session,
	}))
	live.MarkStarted(RunnerOne)
	w.Prompt = prompt.New(prompt.Deps{
		Holds:        hold.NewHolds(hold.NewLocks(), parks),
		Parks:        parks,
		Ledger:       w.Ledger,
		Sweep:        sweep{threads: []string{ThreadID}},
		Terminal:     w.Term,
		Records:      w.Records,
		Runners:      live,
		Settling:     live,
		Order:        live,
		Launches:     live,
		Agents:       w.Agents,
		Homes:        homes{dir: w.Home},
		PromptPlans:  plans{},
		SessionArgs:  plans{},
		RestartPlans: plans{},
		Paths:        paths{},
		Spawner:      w.Spawner,
		Displacer:    w.Displacer,
		API:          w.API,
		Losses:       w.Losses,
		Screens:      w.Screens,
		Attached:     w.Attached,
		Sigils:       sigils{},
		Offers:       w.Offers,
		Handoffs:     w.Handoffs,
		Selections:   w.Records,
		Providers:    w.Providers,
		Phases:       phase.NewPhases(snapshots{}),
		Replacements: live,
		Interrupts:   w.Interrupts,
		Endings:      w.Endings,
		Injections:   w.Injections,
	})
	return w
}

func (w *World) Append(
	t *testing.T,
	kind ledger.Kind,
	turnID string,
	body any,
) {
	t.Helper()
	row, err := ledger.NewRow(kind, turnID, "", body)
	require.NoError(t, err)
	_, _, err = w.Ledger.Append(t.Context(), ThreadID, row)
	require.NoError(t, err)
}

func (w *World) Untouched(
	t *testing.T,
) {
	t.Helper()
}

func (w *World) Turned(
	t *testing.T,
) {
	t.Helper()
	w.Append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: RunnerOne, Provider: "claude"})
	ended, err := ledger.EndTurn(w.State(t), ledger.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.Ledger.Append(t.Context(), ThreadID, ended...)
	require.NoError(t, err)
}

func (w *World) RunningTurn(
	t *testing.T,
) {
	t.Helper()
	w.Append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: RunnerOne, Provider: "claude"})
}

func (w *World) PendingReceipt(
	t *testing.T,
) {
	t.Helper()
	w.Append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
		RequestID: requestB, Text: "earlier", Origin: ledger.OriginCrowbar,
		Delivery: ledger.DeliveryRestart, RunnerID: RunnerOne,
	})
}

func (w *World) APIConnected(
	t *testing.T,
) {
	t.Helper()
	w.API.Links[RunnerOne] = true
}

func (w *World) SettledPrompt(
	t *testing.T,
) {
	t.Helper()
	rows, err := ledger.Settle(w.State(t), anyPending, ledger.ReasonRetracted)
	require.NoError(t, err)
	_, _, err = w.Ledger.Append(t.Context(), ThreadID, rows...)
	require.NoError(t, err)
}

func anyPending(
	ledger.Prompt,
) bool {
	return true
}

func (w *World) State(
	t *testing.T,
) ledger.State {
	t.Helper()
	st, err := w.Ledger.State(t.Context(), ThreadID)
	require.NoError(t, err)
	return st
}

func (w *World) IdleComposer(
	t *testing.T,
) {
	t.Helper()
	w.Screens.State = Recording(t, "idle-fresh-80x24")
}

func (w *World) Pending(
	t *testing.T,
) ledger.Prompt {
	t.Helper()
	got, ok := w.State(t).Receipt(RequestA)
	require.True(t, ok, "no receipt for %s", RequestA)
	return got
}
