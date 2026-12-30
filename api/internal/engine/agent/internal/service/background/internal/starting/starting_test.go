package starting_test

import (
	"cmp"
	"context"
	"errors"
	"testing"
	"time"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domainledger "github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/background/internal/starting"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/claim"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"
)

const owner extension.ID = "tracker"

type records struct {
	rows map[string]record.Record
}

func (r *records) Get(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	found, ok := r.rows[id]
	if !ok {
		return record.Record{}, record.ErrNotFound
	}
	return found, nil
}

func (r *records) List(
	context.Context,
) (
	all []record.Record,
	err error,
) {
	for _, found := range r.rows {
		all = append(all, found)
	}
	return all, nil
}

func (r *records) Apply(
	_ context.Context,
	c asynxModels.Command[record.Record],
) (
	record.Record,
	error,
) {
	current := r.rows[c.AggregateID()]
	if err := c.Validate(&current); err != nil {
		return record.Record{}, err
	}
	r.rows[c.AggregateID()] = c.EmitEvent(&current)
	return r.rows[c.AggregateID()], nil
}

type history struct {
	rows map[string][]ledger.Row
}

func (h *history) State(
	_ context.Context,
	id string,
) (
	ledger.State,
	error,
) {
	return domainledger.Fold(id, h.rows[id]), nil
}

func (h *history) Do(
	ctx context.Context,
	id string,
	decide func(ledger.State) ([]ledger.Row, error),
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	st, _ := h.State(ctx, id)
	rows, err := decide(st)
	if err != nil {
		return nil, st, err
	}
	return h.Append(ctx, id, rows...)
}

func (h *history) Append(
	ctx context.Context,
	id string,
	rows ...ledger.Row,
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	h.rows[id] = append(h.rows[id], rows...)
	st, err := h.State(ctx, id)
	return rows, st, err
}

func (h *history) say(
	ctx context.Context,
	id string,
	requestID string,
	text string,
) error {
	row, err := ledger.NewRow(ledger.KindUserMessage, requestID, "", prompt.UserMessage{
		RequestID: requestID, Text: text, Origin: prompt.OriginCrowbar, Sender: submission.SenderOf(ctx),
	})
	if err != nil {
		return err
	}
	_, _, err = h.Append(ctx, id, row)
	return err
}

type world struct {
	records   *records
	history   *history
	refusal   error
	armed     []time.Duration
	halted    []string
	sent      []string
	states    map[string]background.State
	levels    []string
	looked    []string
	steps     []string
	fallback  string
	unarmable error
	chats     starting.Starting
}

func newWorld() (w *world) {
	w = &world{
		records: &records{rows: map[string]record.Record{}},
		history: &history{rows: map[string][]ledger.Row{}},
		states:  map[string]background.State{},
		levels:  []string{"guarded", "trusted"},
	}
	store := memory.NewStore(func(c agent.ClaimCancellation) string { return c.Thread })
	w.chats = starting.New(starting.Deps{
		Keys: claim.New(store, exclusion.NewLocks(), w.records), Records: w.records, Writer: w, Runs: w,
		Providers: w, Failer: w, Ledger: w.history, Folders: folders{}, Paths: paths{}, Roots: roots{},
		Judge: w, Sending: presence.NewRunning(), Arm: w.arm, Halt: w.halt, Look: w.look,
	})
	return w
}

func (w *world) Create(
	_ context.Context,
	spec creator.Spec,
) (
	made record.Record,
	err error,
) {
	made = record.Record{
		ID: spec.ID, SpaceID: spec.SpaceID, Title: spec.Title, Prompt: spec.Prompt, ProviderID: spec.ProviderID,
		PermissionLevel: spec.PermissionLevel, Cwd: spec.Cwd, CreatedBy: spec.CreatedBy, Background: spec.Background, State: record.StatePending,
	}
	w.records.rows[spec.ID] = made
	return made, nil
}

func (w *world) Start(
	ctx context.Context,
	id string,
) (
	record.Record,
	error,
) {
	found := w.records.rows[id]
	found.State = record.StateReady
	w.records.rows[id] = found
	_, err := w.Send(submission.WithSender(ctx, background.AuthorExtension), id, found.Prompt, "first-"+id, "", nil)
	return found, err
}

func (w *world) Send(
	ctx context.Context,
	threadID string,
	text string,
	requestID string,
	_ string,
	_ *selection.Chat,
) (
	submission.Submission,
	error,
) {
	if w.refusal != nil {
		return submission.Submission{}, w.refusal
	}
	st, _ := w.history.State(ctx, threadID)
	if prior, ok := st.Receipt(requestID); ok {
		return submission.Submission{}, refusedAgain(prior)
	}
	w.sent = append(w.sent, text)
	w.steps = append(w.steps, "send")
	return submission.Submission{}, w.history.say(ctx, threadID, requestID, text)
}

func refusedAgain(
	prior prompt.Prompt,
) error {
	if prior.Status == prompt.StatusSettled {
		return submission.ErrRequestIDConflict
	}
	return nil
}

func (w *world) List(
	context.Context,
) (
	[]agent.Provider,
	error,
) {
	return []agent.Provider{{ID: "levelled", PermissionLevels: w.levels}, {ID: "unlevelled"}}, nil
}

func (w *world) Default(
	context.Context,
	string,
) (
	string,
	error,
) {
	return w.fallback, nil
}

func (w *world) Fail(
	_ context.Context,
	id string,
	reason string,
) (
	record.Record,
	error,
) {
	found := w.records.rows[id]
	found.State, found.Reason = record.StateFailed, reason
	w.records.rows[id] = found
	return found, nil
}

func (w *world) Of(
	_ context.Context,
	id string,
) (
	quiet.Verdict,
	error,
) {
	return quiet.Verdict{State: cmp.Or(w.states[id], background.StateQuiet)}, nil
}

func (w *world) look(
	_ context.Context,
	id string,
) {
	w.looked = append(w.looked, id)
	w.steps = append(w.steps, "look")
}

func (w *world) arm(
	_ context.Context,
	_ string,
	limit time.Duration,
) error {
	w.armed = append(w.armed, limit)
	w.steps = append(w.steps, "arm")
	return w.unarmable
}

func (w *world) halt(
	_ context.Context,
	id string,
	cause string,
) error {
	w.halted = append(w.halted, id+" "+cause)
	return nil
}

type folders struct{}

func (folders) FolderID(
	_ context.Context,
	_ extension.ID,
	_ string,
	key folder.Key,
) (
	string,
	error,
) {
	return string(key), nil
}

func (folders) TargetID(
	_ context.Context,
	_ extension.ID,
	_ string,
	key folder.Key,
) (
	string,
	error,
) {
	return string(key), nil
}

func (folders) KeyOf(
	context.Context,
	string,
) (
	folder.Key,
	error,
) {
	return "", nil
}

type paths struct{}

func (paths) Path(
	_ context.Context,
	folderID string,
) (
	string,
	error,
) {
	if folderID == "bare" {
		return "", nil
	}
	return "/rows/" + folderID, nil
}

type roots struct{}

func (roots) Root(
	context.Context,
	string,
) (
	string,
	error,
) {
	return "/space", nil
}

func order() background.Start {
	return background.Start{
		Owner: owner, Key: "run-1", SpaceID: "s1", Folder: "repo", Prompt: "look",
		Provider: "levelled", Level: "trusted", Limit: time.Hour,
	}
}

func (w *world) only(
	t *testing.T,
) (one record.Record) {
	t.Helper()
	require.Len(t, w.records.rows, 1)
	all, err := w.records.List(t.Context())
	require.NoError(t, err)
	return all[0]
}

func TestStartingStart_MakesTheChatAndSendsItsMessage(t *testing.T) {
	tests := []struct {
		name  string
		order func(*background.Start)
		cwd   string
		level string
	}{
		{name: "in its row's directory", order: func(*background.Start) {}, cwd: "/rows/repo", level: "trusted"},
		{name: "where it was told", order: func(s *background.Start) { s.Cwd = "/elsewhere" }, cwd: "/elsewhere", level: "trusted"},
		{name: "in the space root for a row without one", order: func(s *background.Start) { s.Folder = "bare" }, cwd: "/space", level: "trusted"},
		{name: "with no level for a provider without levels", order: func(s *background.Start) { s.Provider = "unlevelled" }, cwd: "/rows/repo"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w, start := newWorld(), order()
			tc.order(&start)

			id, err := w.chats.Start(t.Context(), start)

			require.NoError(t, err)
			made := w.only(t)
			assert.Equal(t, id.String(), made.ID)
			assert.Equal(t, tc.cwd, made.Cwd)
			assert.Equal(t, tc.level, made.PermissionLevel)
			assert.Equal(t, []string{"look"}, w.sent)
			assert.Equal(t, []time.Duration{time.Hour}, w.armed)
		})
	}
}

func TestStartingStart_UsesTheDefaultAgentOrSaysThereIsNone(t *testing.T) {
	tests := []struct {
		name     string
		fallback string
		want     error
	}{
		{name: "the default one", fallback: "levelled"},
		{name: "none set up", want: starting.ErrNoProvider},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w, start := newWorld(), order()
			w.fallback, start.Provider = tc.fallback, ""

			_, err := w.chats.Start(t.Context(), start)

			require.ErrorIs(t, err, tc.want)
		})
	}
}

type crash func(t *testing.T, w *world, id string)

func beforeAnything(
	*testing.T,
	*world,
	string,
) {
}

func afterMaking(
	t *testing.T,
	w *world,
	id string,
) {
	t.Helper()
	_, err := w.Create(t.Context(), creator.Spec{ID: id, SpaceID: "s1", Prompt: "look", CreatedBy: owner.String(), Background: true})
	require.NoError(t, err)
}

func afterReadying(
	t *testing.T,
	w *world,
	id string,
) {
	t.Helper()
	afterMaking(t, w, id)
	found := w.records.rows[id]
	found.State = record.StateReady
	w.records.rows[id] = found
}

func afterRecording(
	t *testing.T,
	w *world,
	id string,
) {
	t.Helper()
	afterReadying(t, w, id)
	require.NoError(t, w.history.say(t.Context(), id, "lost", "look"))
	w.cutOff(t, id)
}

func (w *world) cutOff(
	t *testing.T,
	id string,
) {
	t.Helper()
	st, err := w.history.State(t.Context(), id)
	require.NoError(t, err)
	for _, waiting := range st.PendingPrompts() {
		row, err := ledger.NewRow(ledger.KindPromptSettled, "", "", prompt.Settled{RequestID: waiting.RequestID, Reason: prompt.ReasonDaemonRestart})
		require.NoError(t, err)
		_, _, err = w.history.Append(t.Context(), id, row)
		require.NoError(t, err)
	}
}

func TestStartingStart_GoesOnWhereACrashLeftIt(t *testing.T) {
	tests := []struct {
		name  string
		crash crash
	}{
		{name: "before the chat was made", crash: beforeAnything},
		{name: "after it was made", crash: afterMaking},
		{name: "after it was marked ready", crash: afterReadying},
		{name: "after the message was written down", crash: afterRecording},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld()
			id := claim.New(nil, nil, nil).Thread(owner, "run-1")
			tc.crash(t, w, id)

			_, err := w.chats.Start(t.Context(), order())

			require.NoError(t, err)
			assert.Equal(t, id, w.only(t).ID)
			assert.Equal(t, []string{"look"}, sentTimes(t, w, id))
			_, err = w.chats.Start(t.Context(), order())
			require.NoError(t, err)
			assert.Equal(t, []string{"look"}, sentTimes(t, w, id))
		})
	}
}

func sentTimes(
	t *testing.T,
	w *world,
	id string,
) (texts []string) {
	t.Helper()
	st, err := w.history.State(t.Context(), id)
	require.NoError(t, err)
	for _, waiting := range st.PendingPrompts() {
		texts = append(texts, waiting.Text)
	}
	return texts
}

func TestStartingStart_AMessageThatCannotBeDeliveredFailsTheChatWithTheReason(t *testing.T) {
	tests := []struct {
		name  string
		crash crash
	}{
		{name: "the first time", crash: beforeAnything},
		{name: "after a crash", crash: afterReadying},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld()
			w.refusal = errors.New("not signed in")
			tc.crash(t, w, claim.New(nil, nil, nil).Thread(owner, "run-1"))

			_, err := w.chats.Start(t.Context(), order())

			require.NoError(t, err)
			assert.Equal(t, record.StateFailed, w.only(t).State)
			assert.NotEmpty(t, w.only(t).Reason)
		})
	}
}

func TestStartingStart_AKeyUsedInAnotherSpaceIsRefused(t *testing.T) {
	w, elsewhere := newWorld(), order()
	_, err := w.chats.Start(t.Context(), order())
	require.NoError(t, err)
	elsewhere.SpaceID = "s2"

	_, err = w.chats.Start(t.Context(), elsewhere)

	require.ErrorIs(t, err, starting.ErrNotOwned)
}

func TestStartingStart_ASecondCrashStillEndsWithTheMessageSent(t *testing.T) {
	w := newWorld()
	id, err := w.chats.Start(t.Context(), order())
	require.NoError(t, err)

	for range 3 {
		w.cutOff(t, id.String())
		_, err = w.chats.Start(t.Context(), order())
		require.NoError(t, err)
		require.Equal(t, record.StateReady, w.only(t).State)
		require.Equal(t, []string{"look"}, sentTimes(t, w, id.String()))
	}
}

func TestStartingStart_ArmsTheLimitBeforeItSends(t *testing.T) {
	w := newWorld()

	_, err := w.chats.Start(t.Context(), order())

	require.NoError(t, err)
	assert.Equal(t, []string{"look", "arm", "send", "look"}, w.steps)
}
