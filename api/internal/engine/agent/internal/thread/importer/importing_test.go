package importer_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/creation"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/importer"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	spaceID   = "s1"
	threadID  = "t1"
	folderKey = "f1"
)

type memory struct {
	rows    map[string]record.Record
	deleted map[string]bool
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
	return next, nil
}

func (m *memory) Existing(
	ctx context.Context,
	id string,
) (
	record.Record,
	bool,
	error,
) {
	if m.deleted[id] {
		return record.Record{}, false, record.ErrDeleted
	}
	row, err := m.Get(ctx, id)
	if errors.Is(err, record.ErrNotFound) {
		return record.Record{}, false, nil
	}
	return row, err == nil, err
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
	context.Context,
	string,
) (
	string,
	error,
) {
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

func newImporter() (
	importing importer.Importer,
	records *memory,
	at *placement,
) {
	records = &memory{rows: map[string]record.Record{}, deleted: map[string]bool{}}
	at = &placement{}
	importing = importer.New(importer.Deps{Records: records, Placement: at, Existing: records})
	return importing, records, at
}

func importSpec() creation.ImportSpec {
	return creation.ImportSpec{
		ID: threadID, SpaceID: spaceID, Title: "Old chat", Cwd: "/w", ProviderID: "codex", Surface: model.SurfaceChat,
	}
}

func TestImporterImport_StoresTheRecordAndPlacesItWithItsOrder(t *testing.T) {
	importing, _, at := newImporter()
	spec := importSpec()
	spec.Folder = folderKey
	spec.ParentThread = "parent"
	spec.Order = 4

	got, err := importing.Import(t.Context(), spec)

	require.NoError(t, err)
	assert.Equal(t, record.StateReady, got.State)
	assert.Equal(t, "Old chat", got.Title)
	assert.Equal(t, []placed{{
		Space:     spaceID,
		Thread:    threadID,
		Placement: folder.Placement{Folder: folderKey, ParentThread: domainthread.ID("parent"), Order: 4},
	}}, at.placed)
}

func TestImporterImport_IsIdempotentOnTheId(t *testing.T) {
	importing, _, at := newImporter()
	first, err := importing.Import(t.Context(), importSpec())
	require.NoError(t, err)

	again, err := importing.Import(t.Context(), importSpec())

	require.NoError(t, err)
	assert.Equal(t, first, again)
	assert.Len(t, at.placed, 1)
}

func TestImporterImport_AForgottenIdWritesNothing(t *testing.T) {
	importing, records, _ := newImporter()
	records.deleted[threadID] = true

	_, err := importing.Import(t.Context(), importSpec())

	require.ErrorIs(t, err, record.ErrDeleted)
}

func TestImporterImport_RejectsAnUnknownSurface(t *testing.T) {
	importing, _, _ := newImporter()
	spec := importSpec()
	spec.Surface = "voice"

	_, err := importing.Import(t.Context(), spec)

	require.ErrorIs(t, err, record.ErrUnknownSurface)
}

func TestImporterImport_AFailedPlacementLeavesNoRecordAndRetries(t *testing.T) {
	importing, records, at := newImporter()
	at.fail = errors.New("place failed")

	_, err := importing.Import(t.Context(), importSpec())

	require.ErrorContains(t, err, "place failed")
	_, getErr := records.Get(t.Context(), threadID)
	require.ErrorIs(t, getErr, record.ErrNotFound)
	at.fail = nil
	_, err = importing.Import(t.Context(), importSpec())
	require.NoError(t, err)
}
