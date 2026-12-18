package store_test

import (
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	threadcreate "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/create"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/edit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func TestRecords_CreateCommitsTheRecordAndItsFactTogether(t *testing.T) {
	h := fixture.Open(t)

	record := h.Create(t, fixture.ThreadID, fixture.SpaceID)

	got, err := h.Records.Get(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	assert.Equal(t, record, got)
	assert.Equal(t, threadrecord.Record{
		ID: fixture.ThreadID, SpaceID: fixture.SpaceID, Cwd: "/work", Surface: "chat", ProviderID: "claude", CreatedAt: fixture.CreatedAt(),
	}, got)
	assert.Equal(t, []event.Name{event.ThreadCreated}, h.Outbox.Names())
	assert.Equal(t, 1, h.FactCount(t))
}

func TestRecords_EveryWriteEmitsItsFact(t *testing.T) {
	h := fixture.Open(t)
	ctx := t.Context()
	h.Create(t, fixture.ThreadID, fixture.SpaceID)

	_, err := h.Records.Apply(ctx, edit.SetTitle{ThreadID: fixture.ThreadID, Title: "Notes", Source: "user"})
	require.NoError(t, err)
	_, err = h.Records.Apply(ctx, edit.SetSelection{ThreadID: fixture.ThreadID, Model: "m", Effort: "high"})
	require.NoError(t, err)
	require.NoError(t, h.Records.Forget(ctx, fixture.ThreadID))

	assert.Equal(t, []event.Name{
		event.ThreadCreated, event.ThreadChanged, event.ThreadChanged, event.ThreadDeleted,
	}, h.Outbox.Names())
	assert.Equal(t, 4, h.FactCount(t))
	_, err = h.Records.Get(ctx, fixture.ThreadID)
	assert.ErrorIs(t, err, fault.ErrNotFound)
}

func TestRecords_AFailedEmitRollsBackTheWriteAndTheFact(t *testing.T) {
	h := fixture.Open(t)
	h.Outbox.FailOn = event.ThreadCreated
	ctx := t.Context()

	_, err := h.Records.Apply(ctx, threadcreate.Create{ID: fixture.ThreadID, SpaceID: fixture.SpaceID})

	require.ErrorIs(t, err, assert.AnError)
	_, getErr := h.Records.Get(ctx, fixture.ThreadID)
	require.ErrorIs(t, getErr, fault.ErrNotFound)
	_, loadErr := h.Records.Load(ctx, fixture.ThreadID)
	require.ErrorIs(t, loadErr, fault.ErrNotFound)
	assert.Zero(t, h.FactCount(t))
}

func TestRecords_AFailedChangeEmitKeepsThePreviousRecord(t *testing.T) {
	h := fixture.Open(t)
	ctx := t.Context()
	h.Create(t, fixture.ThreadID, fixture.SpaceID)
	h.Outbox.FailOn = event.ThreadChanged

	_, err := h.Records.Apply(ctx, edit.SetTitle{ThreadID: fixture.ThreadID, Title: "Lost"})

	require.ErrorIs(t, err, assert.AnError)
	got, getErr := h.Records.Get(ctx, fixture.ThreadID)
	require.NoError(t, getErr)
	assert.Empty(t, got.Title)
	assert.Equal(t, 1, h.FactCount(t))
}

func idsOf(
	records []threadrecord.Record,
) (
	ids []string,
) {
	ids = make([]string, 0, len(records))
	for _, record := range records {
		ids = append(ids, record.ID)
	}
	return ids
}

func TestRecords_ListsEveryThreadInIDOrder(t *testing.T) {
	h := fixture.Open(t)
	h.Create(t, "b", "s2")
	h.Create(t, "a", "s1")
	h.Create(t, "c", "s1")

	got, err := h.Records.List(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []string{"a", "b", "c"}, idsOf(got))
}

func TestRecords_ListsBySpace(t *testing.T) {
	h := fixture.Open(t)
	h.Create(t, "b", "s2")
	h.Create(t, "a", "s1")
	h.Create(t, "c", "s1")
	tests := []struct {
		space string
		ids   []string
	}{
		{"s1", []string{"a", "c"}},
		{"s2", []string{"b"}},
		{"s9", []string{}},
	}
	for _, tc := range tests {
		t.Run(tc.space, func(t *testing.T) {
			got, err := h.Records.ListBySpace(t.Context(), tc.space)

			require.NoError(t, err)
			assert.Equal(t, tc.ids, idsOf(got))
		})
	}
}

func TestRecords_AMissingThreadIsNotFound(t *testing.T) {
	h := fixture.Open(t)
	ctx := t.Context()

	_, loadErr := h.Records.Load(ctx, "ghost")
	forgetErr := h.Records.Forget(ctx, "ghost")
	_, getErr := h.Records.Get(ctx, "ghost")

	for _, err := range []error{loadErr, forgetErr, getErr} {
		var coded *problem.Error
		require.ErrorIs(t, err, fault.ErrNotFound)
		require.ErrorAs(t, err, &coded)
		assert.Equal(t, problem.NotFound, coded.Code)
	}
}

func TestRecords_LoadReadsTheEventLogAndGetTheProjection(t *testing.T) {
	h := fixture.Open(t)
	ctx := t.Context()
	h.Create(t, fixture.ThreadID, fixture.SpaceID)

	loaded, err := h.Records.Load(ctx, fixture.ThreadID)
	require.NoError(t, err)
	got, err := h.Records.Get(ctx, fixture.ThreadID)
	require.NoError(t, err)

	assert.Equal(t, loaded, got)
}

func TestRecords_ReopeningKeepsTheRowsAndHealsAnEmptyReadModel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent.db")
	first := fixture.OpenAt(t, path)
	first.Create(t, fixture.ThreadID, fixture.SpaceID)
	_, err := first.DB.ExecContext(t.Context(), "DELETE FROM thread_records")
	require.NoError(t, err)
	require.NoError(t, first.Records.Shutdown(t.Context()))

	second := fixture.OpenAt(t, path)

	got, err := second.Records.Get(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	assert.Equal(t, fixture.SpaceID, got.SpaceID)
	assert.Empty(t, second.Outbox.Names(), "healing re-announces nothing")
}
