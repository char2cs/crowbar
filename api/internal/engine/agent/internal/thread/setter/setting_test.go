package setter_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/setter"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"
)

const threadID = "t1"

type memory struct {
	rows map[string]record.Record
	back []string
}

func (m *memory) inChat(
	_ context.Context,
	threadID string,
) {
	m.back = append(m.back, threadID)
}

func newMemory(
	seed ...record.Record,
) (
	m *memory,
) {
	m = &memory{rows: map[string]record.Record{}}
	for _, row := range seed {
		m.rows[row.ID] = row
	}
	return m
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

type levels []string

func (l levels) Levels(
	context.Context,
	string,
) (
	[]string,
	error,
) {
	return l, nil
}

func newSetter() (
	setter.Setter,
	*memory,
) {
	records := newMemory(record.Record{ID: threadID, ProviderID: "claude", State: record.StatePending})
	return setter.New(setter.Deps{Records: records, Permissions: levels{"default", "plan"}, InChat: records.inChat}), records
}

func TestSetterSetPermissionLevel_StoresADeclaredLevelAsExplicit(t *testing.T) {
	setting, records := newSetter()

	require.NoError(t, setting.SetPermissionLevel(t.Context(), threadID, "plan"))

	got, err := records.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, "plan", got.PermissionLevel)
	assert.True(t, got.PermissionLevelExplicit)
}

func TestSetterSetPermissionLevel_RefusesWhatTheProviderDoesNotDeclare(t *testing.T) {
	setting, records := newSetter()

	err := setting.SetPermissionLevel(t.Context(), threadID, "yolo")

	require.ErrorIs(t, err, record.ErrUnknownLevel)
	got, getErr := records.Get(t.Context(), threadID)
	require.NoError(t, getErr)
	assert.False(t, got.PermissionLevelExplicit)
}

func TestSetterSetPermissionLevel_AMissingThread(t *testing.T) {
	setting, _ := newSetter()

	err := setting.SetPermissionLevel(t.Context(), "missing", "plan")

	require.ErrorIs(t, err, record.ErrNotFound)
}

func TestSetterSetSelection(t *testing.T) {
	setting, records := newSetter()

	require.NoError(t, setting.SetSelection(t.Context(), threadID, "opus", "high"))

	got, err := records.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, "opus", got.Model)
	assert.Equal(t, "high", got.Effort)
	require.ErrorIs(t, setting.SetSelection(t.Context(), "missing", "m", "e"), record.ErrNotFound)
}

func TestSetterSetSurface_StoresAKnownSurfaceAndSaysWhenTheThreadIsBackInTheChat(t *testing.T) {
	for surface, back := range map[string][]string{model.SurfaceTerminal: nil, model.SurfaceChat: {threadID}} {
		t.Run(surface, func(t *testing.T) {
			setting, records := newSetter()

			require.NoError(t, setting.SetSurface(t.Context(), threadID, surface))

			got, err := records.Get(t.Context(), threadID)
			require.NoError(t, err)
			assert.Equal(t, surface, got.Surface)
			assert.Equal(t, back, records.back)
		})
	}
}

func TestSetterSetSurface_Refusals(t *testing.T) {
	for name, tc := range map[string]struct {
		id      string
		surface string
		err     error
	}{
		"unknown surface": {threadID, "voice", record.ErrUnknownSurface},
		"missing thread":  {"missing", model.SurfaceChat, record.ErrNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			setting, _ := newSetter()

			err := setting.SetSurface(t.Context(), tc.id, tc.surface)

			require.ErrorIs(t, err, tc.err)
		})
	}
}
