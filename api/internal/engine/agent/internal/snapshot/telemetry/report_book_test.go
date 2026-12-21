package telemetry_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	modeltelemetry "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/telemetry"
)

type memoryPersistence struct {
	Rows      map[string]modeltelemetry.ChatTelemetry
	saveErr   error
	deleteErr error
	findErr   error
}

func newMemoryPersistence() *memoryPersistence {
	return &memoryPersistence{Rows: map[string]modeltelemetry.ChatTelemetry{}}
}

func (m *memoryPersistence) Save(
	_ context.Context,
	row modeltelemetry.ChatTelemetry,
) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.Rows[row.ChatID] = row
	return nil
}

func (m *memoryPersistence) Delete(
	_ context.Context,
	threadID string,
) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	delete(m.Rows, threadID)
	return nil
}

func (m *memoryPersistence) FindAll(
	context.Context,
) (
	rows []modeltelemetry.ChatTelemetry,
	err error,
) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	rows = make([]modeltelemetry.ChatTelemetry, 0, len(m.Rows))
	for _, row := range m.Rows {
		rows = append(rows, row)
	}
	return rows, nil
}

func TestTelemetrySetPersistsAndGetReadsBack(t *testing.T) {
	persist := newMemoryPersistence()
	store := telemetry.NewTelemetry(t.Context(), persist)

	store.Set(t.Context(), "t1", Report())

	got, ok := store.Get("t1")
	require.True(t, ok)
	assert.Equal(t, Report(), got)
	assert.Contains(t, persist.Rows, "t1")
	_, ok = store.Get("t2")
	assert.False(t, ok)
}

func TestTelemetryHydratesFromPersistenceAndSkipsUndecodableRows(t *testing.T) {
	persist := newMemoryPersistence()
	telemetry.NewTelemetry(t.Context(), persist).Set(t.Context(), "t1", Report())
	persist.Rows["bad"] = modeltelemetry.ChatTelemetry{ChatID: "bad", ReportJSON: "{"}

	store := telemetry.NewTelemetry(t.Context(), persist)

	got, ok := store.Get("t1")
	require.True(t, ok)
	assert.Equal(t, Report(), got)
	_, ok = store.Get("bad")
	assert.False(t, ok)
}

func TestTelemetryHydrateFailureStartsEmpty(t *testing.T) {
	persist := newMemoryPersistence()
	persist.findErr = errors.New("disk gone")

	store := telemetry.NewTelemetry(t.Context(), persist)

	_, ok := store.Get("t1")
	assert.False(t, ok)
}

func TestTelemetryForgetDropsTheReportAndItsRow(t *testing.T) {
	persist := newMemoryPersistence()
	store := telemetry.NewTelemetry(t.Context(), persist)
	store.Set(t.Context(), "t1", Report())

	store.Forget(t.Context(), "t1")

	_, ok := store.Get("t1")
	assert.False(t, ok)
	assert.Empty(t, persist.Rows)
}

func TestTelemetryKeepsTheReportWhenPersistenceFails(t *testing.T) {
	persist := newMemoryPersistence()
	persist.saveErr = errors.New("disk full")
	persist.deleteErr = errors.New("disk full")
	store := telemetry.NewTelemetry(t.Context(), persist)

	store.Set(t.Context(), "t1", Report())
	_, held := store.Get("t1")
	store.Forget(t.Context(), "t1")
	_, gone := store.Get("t1")

	assert.True(t, held)
	assert.False(t, gone)
}

func Report() modeltelemetry.Telemetry {
	return modeltelemetry.Telemetry{
		ObservedAt: time.Unix(2_000, 0).UTC(),
		Source:     modeltelemetry.SourceCallback,
		Model:      &modeltelemetry.Identity{ID: "opus"},
	}
}
