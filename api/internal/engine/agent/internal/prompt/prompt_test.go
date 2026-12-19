package prompt_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/fixture"

	corepaths "github.com/char2cs/crowbar/api/internal/core/paths"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	modelsession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/retract"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/target"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	threadID  = "t1"
	requestA  = "11111111-1111-4111-8111-111111111111"
	requestB  = "22222222-2222-4222-8222-222222222222"
	runnerOne = "r1"
	session   = "pty-1"
)

type agents struct {
	byProvider map[string]*descriptor.Descriptor
	err        error
}

func (a *agents) Resolve(
	_ context.Context,
	_ string,
	providerID string,
) (
	target.Target,
	error,
) {
	if a.err != nil {
		return target.Target{}, a.err
	}
	return target.Target{Descriptor: a.byProvider[providerID], Cwd: "/work"}, nil
}

type homes struct{ dir string }

func (h homes) Home() (
	string,
	error,
) {
	return h.dir, nil
}

type api struct {
	mu        sync.Mutex
	connected map[string]bool
	pushed    []map[string]string
	err       error
}

func (a *api) Push(
	_ context.Context,
	_ string,
	values map[string]string,
) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.pushed = append(a.pushed, values)
	return a.err
}

func (a *api) Connected(
	runnerID string,
) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.connected[runnerID]
}

type screens struct{ screen terminal.ScreenState }

func (s *screens) Screen(
	string,
) (
	terminal.ScreenState,
	error,
) {
	return s.screen, nil
}

type attached map[string]bool

func (a attached) Attached(
	runnerID string,
) bool {
	return a[runnerID]
}

type sigils struct{}

func (sigils) Guard(
	_ []string,
	_ string,
	_ string,
	text string,
) string {
	return text
}

type offers struct{ models, efforts []string }

func (o offers) Models(
	*descriptor.Descriptor,
) []string {
	return o.models
}

func (o offers) Efforts(
	*descriptor.Descriptor,
	string,
) []string {
	return o.efforts
}

type handoffs struct {
	conversation string
	turns        []domain.LedgerTurn
	assembled    int
	resuming     bool
	leftAt       time.Time
}

func (h *handoffs) AssembleFresh(
	context.Context,
	string,
) (
	string,
	error,
) {
	h.assembled++
	h.resuming = false
	return h.conversation, nil
}

func (h *handoffs) AssembleResumed(
	_ context.Context,
	_ string,
	leftAt time.Time,
) (
	string,
	error,
) {
	h.assembled++
	h.resuming, h.leftAt = true, leftAt
	return h.conversation, nil
}

type plans struct{}

func (plans) FreshPromptSteps(
	d *descriptor.Descriptor,
) (
	[]modelspawn.Step,
	bool,
) {
	return spawn.FreshPromptSteps(d)
}

func (plans) ResumePromptSteps(
	d *descriptor.Descriptor,
) (
	[]modelspawn.Step,
	bool,
) {
	return spawn.ResumePromptSteps(d)
}

func (plans) ResumeArg(
	d *descriptor.Descriptor,
) (
	string,
	bool,
) {
	return spawn.ResumeArg(d)
}

func (plans) SessionAssignArg(
	d *descriptor.Descriptor,
) (
	string,
	bool,
) {
	return spawn.SessionAssignArg(d)
}

func (plans) SessionPinsRelay(
	d *descriptor.Descriptor,
) bool {
	return spawn.SessionPinsRelay(d)
}

func (plans) RestartRequired(
	d *descriptor.Descriptor,
	launched selection.Selection,
	desired selection.Selection,
) bool {
	return discovery.RestartRequired(d, discovery.Selection(launched), discovery.Selection(desired))
}

type paths struct{}

func (paths) AttachmentsDir(
	crowbarHome string,
	threadID string,
) string {
	return corepaths.AttachmentsDir(crowbarHome, threadID)
}

func (h *handoffs) Turns(
	context.Context,
	string,
) (
	[]domain.LedgerTurn,
	error,
) {
	return h.turns, nil
}

type providers struct{ err error }

func (p *providers) RequireEnabled(
	context.Context,
	string,
) error {
	return p.err
}

type snapshots struct{}

func (snapshots) Touch(
	context.Context,
	string,
) {
}

type sweep struct{ threads []string }

func (s sweep) OpenChats(
	context.Context,
) (
	[]string,
	error,
) {
	return s.threads, nil
}

func (s sweep) CompactingChats(
	context.Context,
) (
	[]string,
	error,
) {
	return nil, nil
}

func (s sweep) Forget(
	context.Context,
	string,
) error {
	return nil
}

type spawner struct {
	live    *table.Table[struct{}]
	api     *api
	viaAPI  bool
	inputs  []launch.SpawnInput
	err     error
	session string
}

func (s *spawner) Spawn(
	_ context.Context,
	threadID string,
	providerID string,
	in launch.SpawnInput,
) (
	string,
	error,
) {
	s.inputs = append(s.inputs, in)
	if s.err != nil {
		return "", s.err
	}
	if s.viaAPI {
		s.api.mu.Lock()
		s.api.connected[in.RunnerID] = true
		s.api.mu.Unlock()
	}
	err := s.live.Add(modelsession.Runner{
		ID: in.RunnerID, ProviderID: providerID, CurrentChatID: threadID, TerminalSession: s.session,
	})
	return in.RunnerID, err
}

type displacer struct {
	live    *table.Table[struct{}]
	keep    bool
	marked  []string
	quitted []string
}

func (d *displacer) MarkDisplaced(
	threadID string,
) {
	d.marked = append(d.marked, threadID)
}

func (d *displacer) QuitOutgoing(
	_ context.Context,
	threadID string,
) error {
	d.quitted = append(d.quitted, threadID)
	if runner, ok := d.live.ByThread(threadID); ok && !d.keep {
		d.live.Remove(runner.ID)
	}
	return nil
}

type losses struct{ lost []string }

func (l *losses) LoseAPISession(
	_ context.Context,
	threadID string,
	_ modelsession.Runner,
	sessionID string,
	_ error,
) {
	l.lost = append(l.lost, threadID+"/"+sessionID)
}

type interrupts struct{ ok bool }

func (i interrupts) Interrupt(
	context.Context,
	modelsession.Runner,
) bool {
	return i.ok
}

type endings struct {
	marked []string
	ended  []string
}

func (e *endings) MarkEnding(
	_ modelsession.Runner,
	cause string,
) bool {
	e.marked = append(e.marked, cause)
	return true
}

func (e *endings) EndMarked(
	_ context.Context,
	runner modelsession.Runner,
) error {
	e.ended = append(e.ended, runner.ID)
	return nil
}

type world struct {
	prompt     *prompt.Prompt
	ledger     *fixture.Ledger
	records    *fixture.Records
	live       *table.Table[struct{}]
	api        *api
	term       *fixture.Terminal
	screens    *screens
	spawner    *spawner
	displacer  *displacer
	losses     *losses
	endings    *endings
	handoffs   *handoffs
	agents     *agents
	attached   attached
	injections *injection.Registry
	home       string
	interrupts *interrupts
	offers     *offers
	providers  *providers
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

func newWorld(
	t *testing.T,
	provider string,
) (
	w *world,
) {
	t.Helper()
	live := table.NewTable[struct{}]()
	parks := hold.NewParks()
	w = &world{
		ledger:     fixture.NewLedger(),
		records:    fixture.NewRecords(map[string]threadrecord.Record{threadID: {ID: threadID, ProviderID: provider}}),
		live:       live,
		api:        &api{connected: map[string]bool{}},
		term:       &fixture.Terminal{},
		screens:    &screens{},
		spawner:    &spawner{live: live, session: "pty-2"},
		displacer:  &displacer{live: live},
		losses:     &losses{},
		endings:    &endings{},
		handoffs:   &handoffs{conversation: "earlier talk"},
		attached:   attached{},
		injections: injection.NewRegistry(),
		home:       t.TempDir(),
		interrupts: &interrupts{},
		offers:     &offers{},
		providers:  &providers{},
		agents: &agents{byProvider: map[string]*descriptor.Descriptor{
			"claude": descriptorOf(t, "claude"),
			"codex":  descriptorOf(t, "codex"),
			"hermes": descriptorOf(t, "hermes"),
		}},
	}
	w.spawner.api = w.api
	require.NoError(t, live.Add(modelsession.Runner{
		ID: runnerOne, ProviderID: provider, CurrentChatID: threadID, TerminalSession: session,
	}))
	live.MarkStarted(runnerOne)
	w.prompt = prompt.New(prompt.Deps{
		Holds:        hold.NewHolds(hold.NewLocks(), parks),
		Parks:        parks,
		Ledger:       w.ledger,
		Sweep:        sweep{threads: []string{threadID}},
		Terminal:     w.term,
		Records:      w.records,
		Runners:      live,
		Settling:     live,
		Order:        live,
		Launches:     live,
		Agents:       w.agents,
		Homes:        homes{dir: w.home},
		PromptPlans:  plans{},
		SessionArgs:  plans{},
		RestartPlans: plans{},
		Paths:        paths{},
		Spawner:      w.spawner,
		Displacer:    w.displacer,
		API:          w.api,
		Losses:       w.losses,
		Screens:      w.screens,
		Attached:     w.attached,
		Sigils:       sigils{},
		Offers:       w.offers,
		Handoffs:     w.handoffs,
		Selections:   w.records,
		Providers:    w.providers,
		Phases:       phase.NewPhases(snapshots{}),
		Replacements: live,
		Interrupts:   w.interrupts,
		Endings:      w.endings,
		Injections:   w.injections,
	})
	return w
}

func (w *world) append(
	t *testing.T,
	kind ledger.Kind,
	turnID string,
	body any,
) {
	t.Helper()
	row, err := ledger.NewRow(kind, turnID, "", body)
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, row)
	require.NoError(t, err)
}

func (w *world) untouched(
	t *testing.T,
) {
	t.Helper()
}

func (w *world) turned(
	t *testing.T,
) {
	t.Helper()
	w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: runnerOne, Provider: "claude"})
	ended, err := ledger.EndTurn(w.state(t), ledger.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, ended...)
	require.NoError(t, err)
}

func (w *world) runningTurn(
	t *testing.T,
) {
	t.Helper()
	w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: runnerOne, Provider: "claude"})
}

func (w *world) pendingReceipt(
	t *testing.T,
) {
	t.Helper()
	w.append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
		RequestID: requestB, Text: "earlier", Origin: ledger.OriginCrowbar,
		Delivery: ledger.DeliveryRestart, RunnerID: runnerOne,
	})
}

func (w *world) apiConnected(
	t *testing.T,
) {
	t.Helper()
	w.api.connected[runnerOne] = true
}

func (w *world) settledPrompt(
	t *testing.T,
) {
	t.Helper()
	rows, err := ledger.Settle(w.state(t), anyPending, ledger.ReasonRetracted)
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, rows...)
	require.NoError(t, err)
}

func anyPending(
	ledger.Prompt,
) bool {
	return true
}

func (w *world) state(
	t *testing.T,
) ledger.State {
	t.Helper()
	st, err := w.ledger.State(t.Context(), threadID)
	require.NoError(t, err)
	return st
}

func (w *world) idleComposer(
	t *testing.T,
) {
	t.Helper()
	w.screens.screen = composerRecording(t, "idle-fresh-80x24")
}

func (w *world) pending(
	t *testing.T,
) ledger.Prompt {
	t.Helper()
	got, ok := w.state(t).Receipt(requestA)
	require.True(t, ok, "no receipt for %s", requestA)
	return got
}

func TestSendRestartsTheProviderWithTheCarrier(t *testing.T) {
	w := newWorld(t, "claude")
	w.screens.screen = terminal.ScreenState{Text: "draft", BracketedPaste: true}

	got, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	require.Len(t, w.spawner.inputs, 1)
	in := w.spawner.inputs[0]
	assert.Equal(t, got.RunnerID, in.RunnerID)
	assert.Equal(t, "pty-2", got.TerminalSessionID)
	assert.Equal(t, "hello", in.PromptMessage)
	assert.Equal(t, "earlier talk", in.Conversation)
	assert.NotEmpty(t, in.FinalSteps)
	assert.Equal(t, []string{threadID}, w.displacer.marked)
	assert.Equal(t, []string{threadID}, w.displacer.quitted)
	recorded := w.pending(t)
	assert.Equal(t, ledger.DeliveryRestart, recorded.Delivery)
	assert.Equal(t, got.RunnerID, recorded.RunnerID)
}

func TestSendIsAssignedAFreshSessionWhenTheProviderPinsOne(t *testing.T) {
	w := newWorld(t, "claude")
	w.screens.screen = terminal.ScreenState{Text: "draft", BracketedPaste: true}

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	require.Len(t, w.spawner.inputs, 1)
	launch := w.spawner.inputs[0].Launch
	require.NotNil(t, launch)
	assert.NotNil(t, launch.Assign)
	assert.Empty(t, launch.ResumeID)
}

func TestSendResumesTheBoundSessionOnceItHasTurned(t *testing.T) {
	w := newWorld(t, "claude")
	w.screens.screen = terminal.ScreenState{Text: "draft", BracketedPaste: true}
	w.append(t, ledger.KindSessionBound, "", ledger.SessionBound{
		Provider: "claude", SessionID: "s-1", Cause: ledger.CauseAssigned,
	})
	w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: "old", Provider: "claude", SessionID: "s-1"})
	ended, err := ledger.EndTurn(w.state(t), ledger.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, ended...)
	require.NoError(t, err)

	_, err = w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	require.Len(t, w.spawner.inputs, 1)
	in := w.spawner.inputs[0]
	assert.Equal(t, "s-1", in.Launch.ResumeID)
	assert.True(t, in.Resuming)
}

func TestSendPushesOverAnOpenAPIConnection(t *testing.T) {
	cases := []struct {
		name     string
		provider string
	}{
		{"a provider that also types", "codex"},
		{"an api only provider", "hermes"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, tc.provider)
			w.api.connected[runnerOne] = true
			w.idleComposer(t)

			got, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.NoError(t, err)
			assert.Equal(t, []map[string]string{{"session_id": "", "cwd": "/work", "text": "hello"}}, w.api.pushed)
			assert.Equal(t, runnerOne, got.RunnerID)
			assert.Empty(t, w.term.Writes)
			assert.Empty(t, w.spawner.inputs)
			assert.Equal(t, ledger.DeliveryAPI, w.pending(t).Delivery)
		})
	}
}

func TestSendPushesTheBoundSession(t *testing.T) {
	w := newWorld(t, "codex")
	w.api.connected[runnerOne] = true
	w.append(t, ledger.KindSessionBound, "", ledger.SessionBound{
		Provider: "codex", SessionID: "s-9", Cause: ledger.CauseAssigned,
	})

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	require.Len(t, w.api.pushed, 1)
	assert.Equal(t, "s-9", w.api.pushed[0]["session_id"])
}

func TestSendPushFailureSettlesThePrompt(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		want   error
		reason string
		lost   int
	}{
		{"a lost session", protocol.ErrApidriverSessionLost, refusal.ErrSessionLost, ledger.ReasonSessionLost, 1},
		{"an unknown failure", assert.AnError, refusal.ErrOutcomeUnknown, ledger.ReasonDeliveryFailed, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "codex")
			w.api.connected[runnerOne] = true
			w.api.err = tc.err

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.ErrorIs(t, err, tc.want)
			settled := w.pending(t)
			assert.Equal(t, ledger.PromptStatusSettled, settled.Status)
			assert.Equal(t, tc.reason, settled.Reason)
			assert.Len(t, w.losses.lost, tc.lost)
		})
	}
}

func TestSendRestartsInsteadOfPushingWhenTheSelectionNeedsARestart(t *testing.T) {
	w := newWorld(t, "claude")
	w.api.connected[runnerOne] = true
	record := w.records.Rows[threadID]
	record.Model = "opus"
	w.records.Rows[threadID] = record

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	assert.Empty(t, w.api.pushed)
	assert.Len(t, w.spawner.inputs, 1)
}

func stored(
	t *testing.T,
	w *world,
	name string,
) string {
	t.Helper()
	dir := corepaths.AttachmentsDir(w.home, threadID)
	require.NoError(t, os.MkdirAll(dir, 0o755))
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o600))
	return filepath.ToSlash(path)
}

func TestSendTypedReferencesTheStoredAttachmentFileButRecordsTheLogicalText(t *testing.T) {
	w := newWorld(t, "claude")
	w.idleComposer(t)
	path := stored(t, w, "a.png")
	text := "see [a](chats/" + threadID + "/attachments/a.png) now"

	_, err := w.prompt.Send(t.Context(), threadID, text, requestA)

	require.NoError(t, err)
	assert.Equal(t, []string{"\x1b[200~see [a](" + path + ") now\x1b[201~\r"}, w.term.Writes)
	recorded := w.pending(t)
	assert.Equal(t, text, recorded.Text)
	assert.Equal(t, "see [a]("+path+") now", recorded.Dispatch)
}

func TestSendLeavesReferencesAloneThatAreNotThisThreadsStoredFiles(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"another thread", "[a](chats/other/attachments/a.png)"},
		{"a missing file", "[a](chats/" + threadID + "/attachments/missing.png)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.idleComposer(t)
			stored(t, w, "a.png")

			_, err := w.prompt.Send(t.Context(), threadID, tc.text, requestA)

			require.NoError(t, err)
			assert.Equal(t, []string{"\x1b[200~" + tc.text + "\x1b[201~\r"}, w.term.Writes)
			assert.Empty(t, w.pending(t).Dispatch)
		})
	}
}

func TestSendPushesTheStoredAttachmentFileOverAPI(t *testing.T) {
	w := newWorld(t, "codex")
	w.api.connected[runnerOne] = true
	path := stored(t, w, "a.png")

	_, err := w.prompt.Send(t.Context(), threadID, "[a](chats/"+threadID+"/attachments/a.png) twice [a](chats/"+threadID+"/attachments/a.png)", requestA)

	require.NoError(t, err)
	require.Len(t, w.api.pushed, 1)
	assert.Equal(t, "["+"a]("+path+") twice [a]("+path+")", w.api.pushed[0]["text"])
}

func TestSendRestartFailureSettlesThePrompt(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		want   error
		reason string
	}{
		{"the provider refuses the session", refusal.ErrSpawnRefused, refusal.ErrSessionLost, ledger.ReasonSessionLost},
		{"the command is missing", port.ErrTerminalCommandNotFound, port.ErrTerminalCommandNotFound, ledger.ReasonDeliveryFailed},
		{"an unknown failure", assert.AnError, refusal.ErrOutcomeUnknown, ledger.ReasonDeliveryFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.spawner.err = tc.err

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.ErrorIs(t, err, tc.want)
			settled := w.pending(t)
			assert.Equal(t, ledger.PromptStatusSettled, settled.Status)
			assert.Equal(t, tc.reason, settled.Reason)
		})
	}
}

func TestSendRestartWithAReplacementThatHasNoDeliveryIdentityIsUncertain(t *testing.T) {
	w := newWorld(t, "claude")
	w.spawner.session = ""

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, refusal.ErrOutcomeUnknown)
	assert.Equal(t, ledger.PromptStatusSettled, w.pending(t).Status)
}

func TestSendRestartWithAReplacementOverAPIIsDelivered(t *testing.T) {
	w := newWorld(t, "claude")
	w.spawner.session = ""
	w.spawner.viaAPI = true

	got, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	assert.NotEmpty(t, got.RunnerID)
	assert.Empty(t, got.TerminalSessionID)
}

func TestSendRestartMarksTheOutgoingRunnerAndQuitsItBeforeSpawning(t *testing.T) {
	w := newWorld(t, "claude")

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	assert.Equal(t, []string{threadID}, w.displacer.marked)
	assert.Equal(t, []string{threadID}, w.displacer.quitted)
	_, outgoing := w.live.ByRunner(runnerOne)
	assert.False(t, outgoing)
}

func TestSendRestartIsBusyWhenARunnerRetakesTheThreadWhileTheOutgoingOneQuits(t *testing.T) {
	w := newWorld(t, "claude")
	w.displacer.keep = true

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, refusal.ErrBusy)
	assert.Empty(t, w.spawner.inputs)
	assert.Equal(t, ledger.PromptStatusSettled, w.pending(t).Status)
}

func TestSendRestartsOnlyWhereTheProviderDeclaresTheRestartStrategyOrTheSelectionChanged(t *testing.T) {
	cases := []struct {
		name     string
		strategy string
		model    string
		check    func(*testing.T, *world, error)
	}{
		{"restart strategy", "restart_tui", "", assertRestarted},
		{"another strategy and no change", "hotswap", "", assertUnsupported},
		{"another strategy and a changed model", "hotswap", "opus", assertRestarted},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.agents.byProvider["claude"].Presentation.PromptSubmit.Strategy = tc.strategy
			record := w.records.Rows[threadID]
			record.Model = tc.model
			w.records.Rows[threadID] = record

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			tc.check(t, w, err)
		})
	}
}

func assertRestarted(
	t *testing.T,
	w *world,
	err error,
) {
	t.Helper()
	require.NoError(t, err)
	assert.Len(t, w.spawner.inputs, 1)
}

func assertUnsupported(
	t *testing.T,
	w *world,
	err error,
) {
	t.Helper()
	require.ErrorIs(t, err, refusal.ErrUnsupported)
	assert.Empty(t, w.spawner.inputs)
}

func TestSendWithAnApiOnlyProviderCarriesNoPromptSteps(t *testing.T) {
	w := newWorld(t, "hermes")

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	require.Len(t, w.spawner.inputs, 1)
	assert.Empty(t, w.spawner.inputs[0].FinalSteps)
}

func TestSendWithAProviderThatCannotSubmitPromptsIsUnsupported(t *testing.T) {
	w := newWorld(t, "claude")
	w.agents.byProvider["claude"].Presentation.PromptSubmit = nil

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, refusal.ErrUnsupported)
	assert.Empty(t, w.spawner.inputs)
}

func TestSendWithAProviderThatCannotResumeIsUnsupported(t *testing.T) {
	w := newWorld(t, "claude")
	w.agents.byProvider["claude"].Session.Resume = nil
	w.append(t, ledger.KindSessionBound, "", ledger.SessionBound{
		Provider: "claude", SessionID: "s-1", Cause: ledger.CauseAssigned,
	})
	w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: "old", Provider: "claude", SessionID: "s-1"})
	ended, err := ledger.EndTurn(w.state(t), ledger.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, ended...)
	require.NoError(t, err)

	_, err = w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, refusal.ErrUnsupported)
}

func TestSendAssemblesTheHandoffOnlyUntilTheOutgoingRunnerHasTurned(t *testing.T) {
	cases := []struct {
		name      string
		seed      func(*world, *testing.T)
		assembled int
	}{
		{"the outgoing runner has not turned, planned again after it quits", (*world).untouched, 2},
		{"the outgoing runner has turned", (*world).turned, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			tc.seed(w, t)

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.NoError(t, err)
			assert.Equal(t, tc.assembled, w.handoffs.assembled)
		})
	}
}

func TestSendHandsOffFromTheLastTurnOnTheResumedSession(t *testing.T) {
	w := newWorld(t, "claude")
	older, newer := time.Unix(100, 0), time.Unix(200, 0)
	w.handoffs.turns = []domain.LedgerTurn{
		{Provider: "claude", SessionID: "s-1", At: newer},
		{Provider: "claude", SessionID: "s-1", At: older},
		{Provider: "claude", SessionID: "other", At: time.Unix(300, 0)},
	}
	w.append(t, ledger.KindSessionBound, "", ledger.SessionBound{
		Provider: "claude", SessionID: "s-1", Cause: ledger.CauseAssigned,
	})
	w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: "old", Provider: "claude", SessionID: "s-1"})
	ended, err := ledger.EndTurn(w.state(t), ledger.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, ended...)
	require.NoError(t, err)

	_, err = w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	assert.Equal(t, newer, w.handoffs.leftAt)
	assert.True(t, w.handoffs.resuming)
}

func TestSettleOnBootSettlesEveryPendingPromptAsADaemonRestart(t *testing.T) {
	w := newWorld(t, "claude")
	w.append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
		RequestID: requestA, Text: "hello", Origin: ledger.OriginCrowbar,
		Delivery: ledger.DeliveryRestart, RunnerID: runnerOne,
	})

	require.NoError(t, w.prompt.SettleOnBoot(t.Context()))

	settled := w.pending(t)
	assert.Equal(t, ledger.PromptStatusSettled, settled.Status)
	assert.Equal(t, ledger.ReasonDaemonRestart, settled.Reason)
	assert.Empty(t, w.state(t).PendingPrompts())
}

func TestSettleOnBootWithNothingPendingChangesNothing(t *testing.T) {
	w := newWorld(t, "claude")

	require.NoError(t, w.prompt.SettleOnBoot(t.Context()))

	assert.Empty(t, w.state(t).PendingPrompts())
}

func TestSendTypedFailureSettlesThePrompt(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		want   error
		reason string
	}{
		{"a vanished session", port.ErrTerminalSessionNotFound, refusal.ErrSessionUnavailable, ledger.ReasonDeliveryFailed},
		{"an unknown failure", assert.AnError, refusal.ErrOutcomeUnknown, ledger.ReasonDeliveryFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.idleComposer(t)
			w.term.Err = tc.err

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.ErrorIs(t, err, tc.want)
			settled := w.pending(t)
			assert.Equal(t, ledger.PromptStatusSettled, settled.Status)
			assert.Equal(t, tc.reason, settled.Reason)
		})
	}
}

func TestSendWhileWorkIsOpenIsBusy(t *testing.T) {
	cases := []struct {
		name string
		seed func(*world, *testing.T)
	}{
		{"a running turn", (*world).runningTurn},
		{"a prompt waiting for its receipt", (*world).pendingReceipt},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.screens.screen = terminal.ScreenState{Text: "draft", BracketedPaste: true}
			tc.seed(w, t)

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.ErrorIs(t, err, refusal.ErrBusy)
			assert.Empty(t, w.spawner.inputs)
		})
	}
}

func TestSendIsRefusedWhileAMoveIsReady(t *testing.T) {
	w := newWorld(t, "claude")
	w.idleComposer(t)
	w.append(t, ledger.KindMove, "", ledger.Move{Phase: ledger.MoveRequested, RequestID: "m1", To: "f2"})

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, refusal.ErrMoving)
	assert.Empty(t, w.term.Writes)
	assert.Empty(t, w.spawner.inputs)
}

func TestSendRecordsTheTextTheCarrierAndTheDeliveryOfEachRoute(t *testing.T) {
	cases := []struct {
		name     string
		provider string
		setup    func(*world, *testing.T)
		delivery string
	}{
		{"typed", "claude", (*world).idleComposer, ledger.DeliveryType},
		{"api", "codex", (*world).apiConnected, ledger.DeliveryAPI},
		{"restart", "claude", (*world).untouched, ledger.DeliveryRestart},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, tc.provider)
			tc.setup(w, t)

			got, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.NoError(t, err)
			recorded := w.pending(t)
			assert.Equal(t, "hello", recorded.Text)
			assert.Equal(t, tc.delivery, recorded.Delivery)
			assert.Equal(t, got.RunnerID, recorded.RunnerID)
			assert.Equal(t, ledger.PromptStatusPending, recorded.Status)
		})
	}
}

func TestSendReplaysAPriorPromptWithTheSameRequestIDAndSendsNothing(t *testing.T) {
	w := newWorld(t, "claude")
	w.idleComposer(t)
	first, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)
	require.NoError(t, err)

	again, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	assert.Equal(t, first, again)
	assert.Len(t, w.term.Writes, 1)
	assert.Empty(t, w.spawner.inputs)
}

func TestSendRefusesARequestIDReusedForDifferentTextOrAfterSettling(t *testing.T) {
	cases := []struct {
		name string
		text string
		seed func(*world, *testing.T)
	}{
		{"different text", "other", (*world).untouched},
		{"a settled prompt", "hello", (*world).settledPrompt},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
				RequestID: requestA, Text: "hello", Origin: ledger.OriginCrowbar,
				Delivery: ledger.DeliveryType, RunnerID: runnerOne,
			})
			tc.seed(w, t)

			_, err := w.prompt.Send(t.Context(), threadID, tc.text, requestA)

			require.ErrorIs(t, err, refusal.ErrRequestIDConflict)
		})
	}
}

func TestSendOfAnOrphanedPromptSettlesItAndRefusesItsRequestID(t *testing.T) {
	w := newWorld(t, "claude")
	w.append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
		RequestID: requestA, Text: "hello", Origin: ledger.OriginCrowbar,
		Delivery: ledger.DeliveryRestart, RunnerID: "carrier",
	})

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, refusal.ErrRequestIDConflict)
	assert.Equal(t, ledger.PromptStatusSettled, w.pending(t).Status)
}

func TestSendReplayOfALaunchingCarrierNeedsItsLiveRunner(t *testing.T) {
	w := newWorld(t, "claude")
	w.append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
		RequestID: requestA, Text: "hello", Origin: ledger.OriginCrowbar,
		Delivery: ledger.DeliveryRestart, RunnerID: "carrier",
	})
	end := w.live.BeginLaunch("carrier")
	defer end()

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, fault.ErrNoLiveRunner)
}

func TestSendOfAnUnknownThreadFails(t *testing.T) {
	w := newWorld(t, "claude")

	_, err := w.prompt.Send(t.Context(), "gone", "hello", requestA)

	require.ErrorIs(t, err, fault.ErrDeleted)
}

func TestSendWithAnUnresolvableProviderFails(t *testing.T) {
	w := newWorld(t, "claude")
	boom := assert.AnError
	w.agents.err = boom

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, boom)
}

func TestSendWithNoLiveRunnerNeedsALiveTUI(t *testing.T) {
	w := newWorld(t, "claude")
	w.live.Remove(runnerOne)

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, refusal.ErrSessionUnavailable)
}

func queued(
	t *testing.T,
	w *world,
	delivery string,
) {
	t.Helper()
	w.append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
		RequestID: requestA, Text: "rename it", Origin: ledger.OriginCrowbar, Delivery: delivery, RunnerID: runnerOne,
	})
}

func took(
	t *testing.T,
	w *world,
) {
	t.Helper()
	w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RequestID: requestA, RunnerID: runnerOne, Provider: "claude"})
}

func TestRetractTakesBackAPromptThatNoProviderHolds(t *testing.T) {
	w := newWorld(t, "claude")
	queued(t, w, ledger.DeliveryRestart)

	got, err := w.prompt.Retract(t.Context(), threadID, requestA)

	require.NoError(t, err)
	assert.Equal(t, retract.Result{State: retract.OutcomeRetracted, Text: "rename it"}, got)
	settled := w.pending(t)
	assert.Equal(t, ledger.PromptStatusSettled, settled.Status)
	assert.Equal(t, ledger.ReasonRetracted, settled.Reason)
	assert.Equal(t, []string{domain.AgentExitRetracted}, w.endings.marked)
	assert.Equal(t, []string{runnerOne}, w.endings.ended)
}

func TestRetractRefusesAPromptTheProviderAlreadyHolds(t *testing.T) {
	cases := []struct {
		name     string
		delivery string
		api      bool
	}{
		{"typed", ledger.DeliveryType, false},
		{"pushed over api", ledger.DeliveryAPI, false},
		{"restarted onto an api connection", ledger.DeliveryRestart, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.api.connected[runnerOne] = tc.api
			queued(t, w, tc.delivery)

			_, err := w.prompt.Retract(t.Context(), threadID, requestA)

			require.ErrorIs(t, err, refusal.ErrWithProvider)
			assert.Equal(t, ledger.PromptStatusPending, w.pending(t).Status)
			assert.Empty(t, w.endings.marked)
		})
	}
}

func TestRetractOfAnUnknownPromptIsNotFound(t *testing.T) {
	w := newWorld(t, "claude")

	_, err := w.prompt.Retract(t.Context(), threadID, requestA)

	require.ErrorIs(t, err, problem.ErrNotFound)
}

func TestRetractInterruptsTheTurnOfADeliveredPrompt(t *testing.T) {
	cases := []struct {
		name        string
		interrupted bool
		marked      []string
		ended       []string
	}{
		{"the provider takes the interrupt", true, nil, nil},
		{"the runner is stopped instead", false, []string{domain.AgentExitStopped}, []string{runnerOne}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.interrupts.ok = tc.interrupted
			queued(t, w, ledger.DeliveryType)
			took(t, w)

			got, err := w.prompt.Retract(t.Context(), threadID, requestA)

			require.NoError(t, err)
			assert.Equal(t, retract.Result{State: retract.OutcomeInterrupted, Text: "rename it"}, got)
			assert.Equal(t, tc.marked, w.endings.marked)
			assert.Equal(t, tc.ended, w.endings.ended)
			_, running := w.state(t).RunningTurn()
			assert.False(t, running)
		})
	}
}

func TestRetractOfASettledPromptWhoseTurnClosedConflicts(t *testing.T) {
	w := newWorld(t, "claude")
	queued(t, w, ledger.DeliveryType)
	took(t, w)
	ended, err := ledger.EndTurn(w.state(t), ledger.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, ended...)
	require.NoError(t, err)

	_, err = w.prompt.Retract(t.Context(), threadID, requestA)

	require.ErrorIs(t, err, problem.ErrConflict)
}

func TestRetractOfAnAlreadyRetractedPromptConflicts(t *testing.T) {
	w := newWorld(t, "claude")
	queued(t, w, ledger.DeliveryRestart)
	_, err := w.prompt.Retract(t.Context(), threadID, requestA)
	require.NoError(t, err)

	_, err = w.prompt.Retract(t.Context(), threadID, requestA)

	require.ErrorIs(t, err, problem.ErrConflict)
}

func TestPlanThenLaunchDeliveryStartsAProviderForAThreadWithNoLiveRunner(t *testing.T) {
	w := newWorld(t, "claude")
	w.live.Remove(runnerOne)
	holds := threadhold.NewHolds(threadhold.NewLocks(), threadhold.NewParks())
	hold, _, err := holds.Acquire(t.Context(), threadID)
	require.NoError(t, err)
	defer hold.Release()
	selection := &domain.ChatSelection{Model: "m1"}

	planned, err := w.prompt.PlanDelivery(t.Context(), threadID, "claude")
	require.NoError(t, err)
	got, err := w.prompt.LaunchDelivery(
		t.Context(), hold, w.records.Rows[threadID], requestA, "hello", selection, planned,
	)

	require.NoError(t, err)
	require.Len(t, w.spawner.inputs, 1)
	assert.Equal(t, selection, w.spawner.inputs[0].Selection)
	assert.Equal(t, got.RunnerID, w.spawner.inputs[0].RunnerID)
}

func TestPlanDeliveryOfADisabledProviderFails(t *testing.T) {
	w := newWorld(t, "claude")
	disabled := errors.New("provider disabled")
	w.providers.err = disabled

	_, err := w.prompt.PlanDelivery(t.Context(), threadID, "codex")

	require.ErrorIs(t, err, disabled)
}

func TestSendAfterALostSessionLaunchesFreshAndSaysSo(t *testing.T) {
	w := newWorld(t, "claude")
	w.append(t, ledger.KindSessionBound, "", ledger.SessionBound{
		Provider: "claude", SessionID: "s-1", Cause: ledger.CauseAssigned,
	})
	lost, err := ledger.Lose(w.state(t), "claude", "s-1", "refused", runnerOne)
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, lost...)
	require.NoError(t, err)

	_, err = w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	require.Len(t, w.spawner.inputs, 1)
	assert.True(t, w.spawner.inputs[0].Launch.AfterLoss)
}

func TestSendWithSwitchToAnotherProviderLaunchesThatProvider(t *testing.T) {
	w := newWorld(t, "claude")
	selection := &domain.ChatSelection{Model: "m1"}
	w.offers.models = []string{"m1"}

	got, err := w.prompt.SendWithSwitch(t.Context(), threadID, "hello", requestA, "codex", selection)

	require.NoError(t, err)
	require.Len(t, w.spawner.inputs, 1)
	assert.Equal(t, selection, w.spawner.inputs[0].Selection)
	assert.Equal(t, got.RunnerID, w.spawner.inputs[0].RunnerID)
	provider, _ := w.live.ByThread(threadID)
	assert.Equal(t, "codex", provider.ProviderID)
}

func TestSendWithSwitchRevivesTheLastProviderOfAThreadWithNoLiveRunner(t *testing.T) {
	w := newWorld(t, "claude")
	w.live.Remove(runnerOne)

	_, err := w.prompt.SendWithSwitch(t.Context(), threadID, "hello", requestA, "", nil)

	require.NoError(t, err)
	require.Len(t, w.spawner.inputs, 1)
}

func TestSendWithSwitchOfAThreadThatNoLongerRecordsItsProviderFails(t *testing.T) {
	w := newWorld(t, "claude")
	w.live.Remove(runnerOne)
	record := w.records.Rows[threadID]
	record.ProviderID = ""
	w.records.Rows[threadID] = record

	_, err := w.prompt.SendWithSwitch(t.Context(), threadID, "hello", requestA, "", nil)

	require.ErrorIs(t, err, refusal.ErrProviderUnknown)
}

func TestSetSelectionStoresTheSelectionOfAnUntouchedThread(t *testing.T) {
	w := newWorld(t, "claude")
	w.offers.models = []string{"m1"}
	w.offers.efforts = []string{"low"}

	require.NoError(t, w.prompt.SetSelection(t.Context(), threadID, "m1", "low"))

	record := w.records.Rows[threadID]
	assert.Equal(t, "m1", record.Model)
	assert.Equal(t, "low", record.Effort)
}

func TestSetSelectionRefusesWhatTheProviderDoesNotDeclare(t *testing.T) {
	cases := []struct {
		name   string
		model  string
		effort string
	}{
		{"an unknown model", "nope", ""},
		{"an unknown effort", "m1", "nope"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.offers.models = []string{"m1"}
			w.offers.efforts = []string{"low"}

			err := w.prompt.SetSelection(t.Context(), threadID, tc.model, tc.effort)

			require.ErrorIs(t, err, problem.ErrInvalidArgument)
			assert.Empty(t, w.records.Rows[threadID].Model)
		})
	}
}

func TestSetSelectionAcceptsAnythingFromAProviderThatDiscoversModels(t *testing.T) {
	w := newWorld(t, "codex")

	err := w.prompt.SetSelection(t.Context(), threadID, "whatever", "")

	require.NoError(t, err)
}

func TestSetSelectionDividesTheChatOnlyAfterItsFirstTurn(t *testing.T) {
	cases := []struct {
		name  string
		seed  func(*world, *testing.T)
		kinds int
	}{
		{"before any turn", (*world).untouched, 0},
		{"after a turn", (*world).turned, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.offers.models = []string{"m1"}
			w.offers.efforts = []string{"low"}
			tc.seed(w, t)
			before := w.state(t).Head()

			require.NoError(t, w.prompt.SetSelection(t.Context(), threadID, "m1", "low"))

			assert.Equal(t, before+int64(tc.kinds), w.state(t).Head())
		})
	}
}

func TestSendWithSwitchToTheLiveProviderCommitsTheStagedSelectionAndRestartsToApplyIt(t *testing.T) {
	w := newWorld(t, "claude")
	w.idleComposer(t)
	w.offers.models = []string{"m1"}
	w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: "old", Provider: "claude"})
	ended, err := ledger.EndTurn(w.state(t), ledger.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, ended...)
	require.NoError(t, err)

	_, err = w.prompt.SendWithSwitch(t.Context(), threadID, "hello", requestA, "claude", &domain.ChatSelection{Model: "m1"})

	require.NoError(t, err)
	assert.Equal(t, "m1", w.records.Rows[threadID].Model)
	assert.Empty(t, w.term.Writes)
	assert.Len(t, w.spawner.inputs, 1)
}

func TestSendWithSwitchRefusesASelectionTheProviderDoesNotDeclare(t *testing.T) {
	cases := []struct {
		name      string
		selection domain.ChatSelection
	}{
		{"an unknown model", domain.ChatSelection{Model: "nope"}},
		{"an unknown effort", domain.ChatSelection{Model: "m1", Effort: "nope"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.offers.models = []string{"m1"}
			w.offers.efforts = []string{"low"}

			_, err := w.prompt.SendWithSwitch(t.Context(), threadID, "hello", requestA, "", &tc.selection)

			require.ErrorIs(t, err, problem.ErrInvalidArgument)
			assert.Empty(t, w.spawner.inputs)
		})
	}
}

func TestSendWithSwitchWithAnEmptySelectionValidatesNothing(t *testing.T) {
	w := newWorld(t, "claude")
	w.idleComposer(t)

	_, err := w.prompt.SendWithSwitch(t.Context(), threadID, "hello", requestA, "", &domain.ChatSelection{})

	require.NoError(t, err)
}

func TestSendWithSwitchRefusesADisabledProvider(t *testing.T) {
	w := newWorld(t, "claude")
	w.live.Remove(runnerOne)
	w.providers.err = problem.ErrConflict

	_, err := w.prompt.SendWithSwitch(t.Context(), threadID, "hello", requestA, "", nil)

	require.ErrorIs(t, err, problem.ErrConflict)
	assert.Empty(t, w.spawner.inputs)
}

func TestSendDoesNotTypeWhenAnotherCarrierHoldsTheThread(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*world)
	}{
		{"an api connection", func(w *world) { w.api.connected[runnerOne] = true }},
		{"an attached view", func(w *world) { w.attached[runnerOne] = true }},
		{"a changed model", func(w *world) {
			record := w.records.Rows[threadID]
			record.Model = "opus"
			w.records.Rows[threadID] = record
		}},
		{"a runner with no terminal", func(w *world) {
			w.live.Update(runnerOne, func(runner *modelsession.Runner) { runner.TerminalSession = "" })
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.idleComposer(t)
			tc.setup(w)

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.NoError(t, err)
			assert.Empty(t, w.term.Writes)
		})
	}
}

func TestSendTypesDuringATurnOnlyWhereTheProviderAcceptsIt(t *testing.T) {
	cases := []struct {
		name   string
		during []string
		check  func(*testing.T, *world, error)
	}{
		{"the provider accepts a turn", []string{"turn"}, assertTyped},
		{"the provider accepts none", nil, assertBusy},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.idleComposer(t)
			w.agents.byProvider["claude"].Presentation.PromptSubmit.Type.AcceptsDuring = tc.during
			w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: runnerOne, Provider: "claude"})

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			tc.check(t, w, err)
		})
	}
}

func assertTyped(
	t *testing.T,
	w *world,
	err error,
) {
	t.Helper()
	require.NoError(t, err)
	assert.Len(t, w.term.Writes, 1)
}

func assertBusy(
	t *testing.T,
	w *world,
	err error,
) {
	t.Helper()
	require.ErrorIs(t, err, refusal.ErrBusy)
	assert.Empty(t, w.term.Writes)
}

func composerRecording(
	t *testing.T,
	state string,
) (
	screen terminal.ScreenState,
) {
	t.Helper()
	base := "testdata/claude-composer-" + state + "-2.1.325"
	text, err := os.ReadFile(base + ".screen")
	require.NoError(t, err)
	cursor, err := os.ReadFile(base + ".cursor")
	require.NoError(t, err)
	screen = terminal.ScreenState{Text: string(text)}
	_, err = fmt.Sscanf(string(cursor), "%d %d %t", &screen.CursorRow, &screen.CursorCol, &screen.BracketedPaste)
	require.NoError(t, err)
	mask, err := os.ReadFile(base + ".faint")
	if errors.Is(err, os.ErrNotExist) {
		return screen
	}
	require.NoError(t, err)
	for _, row := range strings.Split(string(mask), "\n") {
		screen.Faint = append(screen.Faint, faintRow(row))
	}
	return screen
}

func faintRow(
	mask string,
) (
	row []bool,
) {
	row = make([]bool, len(mask))
	for i := range mask {
		row[i] = mask[i] == 'f'
	}
	return row
}

func TestComposerReadsEachRecordedClaudeScreen(t *testing.T) {
	cases := []struct {
		state string
		typed bool
	}{
		{"idle-fresh-80x24", true},
		{"idle-fresh-120x40", true},
		{"idle-ghost-80x24", true},
		{"idle-ghost-120x40", true},
		{"midturn-80x24", true},
		{"draft-80x24", false},
		{"draft-120x40", false},
		{"draft-home-80x24", false},
		{"draft-home-120x40", false},
		{"ghost-draft-home-80x24", false},
		{"help-dialog-80x24", false},
		{"paste-bang-80x24", false},
		{"paste-escaped-bang-80x24", false},
		{"paste-multiline-80x24", false},
		{"slash-typed-80x24", false},
	}
	for _, tc := range cases {
		t.Run(tc.state, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.screens.screen = composerRecording(t, tc.state)

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.NoError(t, err)
			assert.Equal(t, tc.typed, len(w.term.Writes) == 1)
			assert.Equal(t, !tc.typed, len(w.spawner.inputs) == 1)
		})
	}
}

func TestComposerNeverMatchesAPlainSpacePrefixAgainstTheNoBreakSpaceRecording(t *testing.T) {
	w := newWorld(t, "claude")
	w.agents.byProvider["claude"].Presentation.PromptSubmit.Type.Composer.RowPrefix = "❯ "
	w.screens.screen = composerRecording(t, "idle-fresh-80x24")

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	assert.Empty(t, w.term.Writes)
	assert.Len(t, w.spawner.inputs, 1)
}

func TestComposerWithNoGhostDeclaredTreatsFaintTextAsADraft(t *testing.T) {
	w := newWorld(t, "claude")
	w.agents.byProvider["claude"].Presentation.PromptSubmit.Type.Composer.Ghost = ""
	w.screens.screen = composerRecording(t, "idle-ghost-80x24")

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	assert.Empty(t, w.term.Writes)
}

func TestComposerJudgesTheCursorRowAgainstThePrefixDisplayWidth(t *testing.T) {
	cases := []struct {
		name   string
		screen terminal.ScreenState
		typed  bool
	}{
		{"cursor after the prefix", terminal.ScreenState{Text: "banner\nあ> \nfooter", CursorRow: 1, CursorCol: 4}, true},
		{"rune count is not the width", terminal.ScreenState{Text: "banner\nあ> \nfooter", CursorRow: 1, CursorCol: 3}, false},
		{"cursor past the prefix", terminal.ScreenState{Text: "banner\nあ> \nfooter", CursorRow: 1, CursorCol: 5}, false},
		{"another row", terminal.ScreenState{Text: "banner\nあ> \nfooter", CursorRow: 0, CursorCol: 4}, false},
		{"past the last row", terminal.ScreenState{Text: "banner\nあ> \nfooter", CursorRow: 3, CursorCol: 4}, false},
		{"before the first row", terminal.ScreenState{Text: "banner\nあ> \nfooter", CursorRow: -1, CursorCol: 4}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.agents.byProvider["claude"].Presentation.PromptSubmit.Type.Composer.RowPrefix = "あ> "
			tc.screen.BracketedPaste = true
			w.screens.screen = tc.screen

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.NoError(t, err)
			assert.Equal(t, tc.typed, len(w.term.Writes) == 1)
		})
	}
}

func TestComposerTextAfterTheCursorMustAllBeFaint(t *testing.T) {
	cases := []struct {
		name  string
		faint string
		typed bool
	}{
		{"a cell after a wide glyph is still a cell", "..ff..ff.", false},
		{"one plain letter is a draft", "..f..fff", false},
		{"blanks need not be faint", "..ff..fff", true},
		{"a cell past the mask is not faint", "..ff", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			typing := w.agents.byProvider["claude"].Presentation.PromptSubmit.Type
			typing.Composer.RowPrefix, typing.Composer.Ghost = "> ", "faint"
			w.screens.screen = terminal.ScreenState{
				Text: "> ab  日x", CursorRow: 0, CursorCol: 2, BracketedPaste: true, Faint: [][]bool{faintRow(tc.faint)},
			}

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.NoError(t, err)
			assert.Equal(t, tc.typed, len(w.term.Writes) == 1)
		})
	}
}

func TestTypedWriteIsOneBracketedPasteThenSubmit(t *testing.T) {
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
			w := newWorld(t, "claude")
			w.idleComposer(t)

			_, err := w.prompt.Send(t.Context(), threadID, tc.text, requestA)

			require.NoError(t, err)
			assert.Equal(t, []string{tc.want}, w.term.Writes)
		})
	}
}

func TestTypedWriteRefusesWhatTheCLIWouldActOnOrIsACommand(t *testing.T) {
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
			w := newWorld(t, "claude")
			w.idleComposer(t)

			_, err := w.prompt.Send(t.Context(), threadID, text, requestA)

			require.NoError(t, err)
			assert.Empty(t, w.term.Writes)
			recorded := w.pending(t)
			assert.Equal(t, ledger.DeliveryRestart, recorded.Delivery)
		})
	}
}

func TestSendTypesIntoAnIdleComposer(t *testing.T) {
	w := newWorld(t, "claude")
	w.idleComposer(t)

	got, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	assert.Equal(t, []string{"\x1b[200~hello\x1b[201~\r"}, w.term.Writes)
	assert.Equal(t, runnerOne, got.RunnerID)
	assert.Equal(t, session, got.TerminalSessionID)
	recorded := w.pending(t)
	assert.Equal(t, ledger.DeliveryType, recorded.Delivery)
	assert.Equal(t, runnerOne, recorded.RunnerID)
	assert.Empty(t, w.spawner.inputs)
}

func TestSendRejectsARequestThatIsNotWellFormed(t *testing.T) {
	cases := []struct {
		name      string
		text      string
		requestID string
	}{
		{"empty text", "", requestA},
		{"blank text", " \n\t", requestA},
		{"oversized text", strings.Repeat("a", 64*1024+1), requestA},
		{"a NUL byte", "a\x00b", requestA},
		{"a request id that is not a UUID", "hello", "not-a-uuid"},
		{"a missing request id", "hello", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")

			_, err := w.prompt.Send(t.Context(), threadID, tc.text, tc.requestID)

			require.ErrorIs(t, err, problem.ErrInvalidArgument)
			assert.Empty(t, w.term.Writes)
			assert.Empty(t, w.spawner.inputs)
		})
	}
}

func TestSendAcceptsTheLargestTextAndNormalisesTheRequestID(t *testing.T) {
	w := newWorld(t, "claude")
	w.idleComposer(t)

	_, err := w.prompt.Send(t.Context(), threadID, strings.Repeat("a", 64*1024), strings.ToUpper(requestA))

	require.NoError(t, err)
	assert.Equal(t, requestA, w.pending(t).RequestID)
}
