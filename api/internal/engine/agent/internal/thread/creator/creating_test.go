package creator_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	domainledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	ledgerqueue "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/queue"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domainprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	spaceID   = "s1"
	threadID  = "t1"
	folderKey = "f1"
	folderDir = "/space/wt"
	rootDir   = "/space"
	ownerID   = "git"
)

type memory struct {
	rows    map[string]record.Record
	deleted map[string]bool
	applied int
}

func newMemory() *memory {
	return &memory{rows: map[string]record.Record{}, deleted: map[string]bool{}}
}

func (m *memory) Get(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	row, ok := m.rows[id]
	if !ok {
		return record.Record{}, record.ErrNotFound
	}
	return row, nil
}

func (m *memory) Deleted(
	_ context.Context,
	id string,
) (
	bool,
	error,
) {
	return m.deleted[id], nil
}

func (m *memory) Apply(
	_ context.Context,
	c asynxModels.Command[record.Record],
) (
	record.Record,
	error,
) {
	var current *record.Record
	if row, ok := m.rows[c.AggregateID()]; ok {
		current = &row
	}
	if err := c.Validate(current); err != nil {
		return record.Record{}, err
	}
	next := c.EmitEvent(current)
	m.rows[c.AggregateID()] = next
	m.applied++
	return next, nil
}

type placed struct {
	Space     string
	Thread    domainthread.ID
	Placement folder.Placement
}

type placement struct {
	fail   error
	placed []placed
}

func (p *placement) Standing(
	context.Context,
	domainthread.ID,
) (
	*folder.Placement,
	error,
) {
	return nil, nil
}

func (p *placement) Place(
	_ context.Context,
	space string,
	id domainthread.ID,
	at folder.Placement,
) error {
	if p.fail != nil {
		return p.fail
	}
	p.placed = append(p.placed, placed{Space: space, Thread: id, Placement: at})
	return nil
}

func (p *placement) Put(
	ctx context.Context,
	space string,
	id domainthread.ID,
	drop folder.Drop,
) error {
	return p.Place(ctx, space, id, drop.At)
}

func (p *placement) Path(
	_ context.Context,
	folderID string,
) (
	string,
	error,
) {
	if folderID == folderKey {
		return folderDir, nil
	}
	return "", nil
}

func (p *placement) State(
	context.Context,
	string,
) (
	folder.State,
	error,
) {
	return folder.Ready(), nil
}

func (p *placement) Owner(
	context.Context,
	string,
) (
	string,
	error,
) {
	return ownerID, nil
}

type firstMessages struct {
	ledger.Ledger
	state domainledger.State
	seq   int64
}

func (f *firstMessages) Do(
	_ context.Context,
	_ string,
	decide func(domainledger.State) ([]domainledger.Row, error),
) (
	rows []domainledger.Row,
	_ domainledger.State,
	err error,
) {
	rows, err = decide(f.state.Clone())
	for _, row := range rows {
		f.seq++
		row.Seq = f.seq
		f.state.Apply(row)
	}
	return rows, f.state, err
}

type world struct {
	messages  *firstMessages
	records   *memory
	placement *placement
	footer    bool
	creating  creator.Creator
}

func newWorld() (
	w *world,
) {
	w = &world{messages: &firstMessages{}, records: newMemory(), placement: &placement{}}
	w.creating = creator.New(creator.Deps{
		Records:   w.records,
		Ledger:    w.messages,
		Placement: w.placement,
		Owners:    w.placement,
		DeclaresFooter: func(
			context.Context,
			extension.ID,
		) (
			bool,
			error,
		) {
			return w.footer, nil
		},
		RequireProvider: func(
			context.Context,
			string,
		) error {
			return nil
		},
		SpaceRoot: func(
			context.Context,
			string,
		) (
			string,
			error,
		) {
			return rootDir, nil
		},
		DefaultLevel: func(context.Context) (
			string,
			error,
		) {
			return "default", nil
		},
		Levels: func(
			context.Context,
			string,
		) (
			[]string,
			error,
		) {
			return []string{"default", "guarded"}, nil
		},
		Now: func() time.Time { return time.Unix(100, 0).UTC() },
	})
	return w
}

func spec() creator.Spec {
	return creator.Spec{ID: threadID, SpaceID: spaceID, Folder: folderKey, Prompt: "hello", PromptID: "first", ProviderID: "claude", Surface: model.SurfaceChat}
}

func TestCreatorCreate_Cwd(t *testing.T) {
	tests := []struct {
		name   string
		footer bool
		mutate func(*creator.Spec)
		cwd    string
	}{
		{"set from the folder path at once", false, func(*creator.Spec) {}, folderDir},
		{"left empty when the owner declares a footer", true, func(*creator.Spec) {}, ""},
		{"set for a terminal thread made without the modal", true, func(s *creator.Spec) {
			s.Surface, s.Prompt = model.SurfaceTerminal, ""
		}, folderDir},
		{"falls back to the space root without a folder", false, func(s *creator.Spec) { s.Folder = "" }, rootDir},
		{"an explicit cwd wins", true, func(s *creator.Spec) { s.Cwd = "/given" }, "/given"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld()
			w.footer = tc.footer
			in := spec()
			tc.mutate(&in)

			got, err := w.creating.Create(t.Context(), in)

			require.NoError(t, err)
			assert.Equal(t, tc.cwd, got.Cwd)
			assert.Equal(t, record.StatePending, got.State)
		})
	}
}

func TestCreatorCreate_StoresThePromptPlacesTheThreadAndSeedsTheLevel(t *testing.T) {
	w := newWorld()
	in := spec()
	in.ParentThread = "parent"
	in.CreatedBy = ownerID

	got, err := w.creating.Create(t.Context(), in)

	require.NoError(t, err)
	assert.Equal(t, "hello", got.Prompt)
	assert.Equal(t, ownerID, got.CreatedBy)
	assert.Equal(t, "default", got.PermissionLevel)
	assert.False(t, got.PermissionLevelExplicit)
	assert.Equal(t, []placed{{
		Space:     spaceID,
		Thread:    threadID,
		Placement: folder.Placement{Folder: folderKey, ParentThread: domainthread.ID("parent")},
	}}, w.placement.placed)
}

func TestCreatorCreate_RecordsTheChosenSelectionAndLevel(t *testing.T) {
	w := newWorld()
	in := spec()
	in.Model, in.Effort, in.PermissionLevel = "opus", "high", "guarded"

	got, err := w.creating.Create(t.Context(), in)

	require.NoError(t, err)
	assert.Equal(t, "opus", got.Model)
	assert.Equal(t, "high", got.Effort)
	assert.Equal(t, "guarded", got.PermissionLevel)
	assert.True(t, got.PermissionLevelExplicit)
}

func TestCreatorCreate_RefusesALevelTheProviderDoesNotDeclare(t *testing.T) {
	w := newWorld()
	in := spec()
	in.PermissionLevel = "everything"

	_, err := w.creating.Create(t.Context(), in)

	require.ErrorIs(t, err, record.ErrUnknownLevel)
	assert.Empty(t, w.placement.placed)
}

func TestCreatorCreate_IsIdempotentOnTheId(t *testing.T) {
	w := newWorld()
	first, err := w.creating.Create(t.Context(), spec())
	require.NoError(t, err)

	again, err := w.creating.Create(t.Context(), spec())

	require.NoError(t, err)
	assert.Equal(t, first, again)
	assert.Len(t, w.placement.placed, 1)
}

func TestCreatorCreate_WritesItsFirstMessageDownOnce(t *testing.T) {
	w := newWorld()
	_, err := w.creating.Create(t.Context(), spec())
	require.NoError(t, err)
	waiting := []ledgerqueue.Message{{RequestID: "first", Text: "hello", First: true, Person: true}}
	assert.Equal(t, waiting, w.messages.state.Queue().Waiting())
	taken, err := ledgerqueue.Withdraw("first", "tb")
	require.NoError(t, err)
	w.messages.state.Apply(taken[0])

	_, err = w.creating.Create(t.Context(), spec())

	require.NoError(t, err)
	assert.Equal(t, domainprompt.FateRetracted, w.messages.state.Outcome("first").State)
	assert.Empty(t, w.messages.state.Queue().Waiting())
}

func TestCreatorCreate_AFirstMessageWithoutAnIDGetsOne(t *testing.T) {
	w := newWorld()
	unnamed := spec()
	unnamed.PromptID = ""

	created, err := w.creating.Create(t.Context(), unnamed)

	require.NoError(t, err)
	assert.Equal(t, domainprompt.FateWaiting, w.messages.state.Outcome(created.PromptID).State)
}

func TestCreatorCreate_AForgottenIdWritesNothing(t *testing.T) {
	w := newWorld()
	w.records.deleted[threadID] = true

	_, err := w.creating.Create(t.Context(), spec())

	require.ErrorIs(t, err, record.ErrDeleted)
	assert.Zero(t, w.records.applied)
	_, getErr := w.records.Get(t.Context(), threadID)
	require.ErrorIs(t, getErr, record.ErrNotFound)
}

func TestCreatorCreate_RejectsAnUnknownSurface(t *testing.T) {
	in := spec()
	in.Surface = "voice"

	_, err := newWorld().creating.Create(t.Context(), in)

	require.ErrorIs(t, err, record.ErrUnknownSurface)
}

func TestCreatorCreate_AFailedPlacementLeavesNoRecordAndRetries(t *testing.T) {
	w := newWorld()
	w.placement.fail = errors.New("place failed")

	_, err := w.creating.Create(t.Context(), spec())

	require.ErrorContains(t, err, "place failed")
	_, getErr := w.records.Get(t.Context(), threadID)
	require.ErrorIs(t, getErr, record.ErrNotFound)
	w.placement.fail = nil
	_, err = w.creating.Create(t.Context(), spec())
	require.NoError(t, err)
	assert.Len(t, w.placement.placed, 1)
}
