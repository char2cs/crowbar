package snapshot_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	threadtelemetry "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type memoryPersistence struct {
	rows      map[string]transcript.AliasAgentChatTelemetry
	saveErr   error
	deleteErr error
	findErr   error
}

func newMemoryPersistence() *memoryPersistence {
	return &memoryPersistence{rows: map[string]transcript.AliasAgentChatTelemetry{}}
}

func (m *memoryPersistence) Save(
	_ context.Context,
	row transcript.AliasAgentChatTelemetry,
) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.rows[row.ChatID] = row
	return nil
}

func (m *memoryPersistence) Delete(
	_ context.Context,
	threadID string,
) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	delete(m.rows, threadID)
	return nil
}

func (m *memoryPersistence) FindAll(
	context.Context,
) (
	rows []transcript.AliasAgentChatTelemetry,
	err error,
) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	rows = make([]transcript.AliasAgentChatTelemetry, 0, len(m.rows))
	for _, row := range m.rows {
		rows = append(rows, row)
	}
	return rows, nil
}

func report() threadtelemetry.Telemetry {
	return threadtelemetry.Telemetry{
		ObservedAt: time.Unix(2_000, 0).UTC(),
		Source:     telemetry.SourceCallback,
		Model:      &telemetry.Identity{ID: "opus"},
	}
}

func TestTelemetrySetPersistsAndGetReadsBack(t *testing.T) {
	persist := newMemoryPersistence()
	store := snapshot.NewTelemetry(t.Context(), persist)

	store.Set(t.Context(), "t1", report())

	got, ok := store.Get("t1")
	require.True(t, ok)
	assert.Equal(t, report(), got)
	assert.Contains(t, persist.rows, "t1")
	_, ok = store.Get("t2")
	assert.False(t, ok)
}

func TestTelemetryHydratesFromPersistenceAndSkipsUndecodableRows(t *testing.T) {
	persist := newMemoryPersistence()
	snapshot.NewTelemetry(t.Context(), persist).Set(t.Context(), "t1", report())
	persist.rows["bad"] = transcript.AliasAgentChatTelemetry{ChatID: "bad", ReportJSON: "{"}

	store := snapshot.NewTelemetry(t.Context(), persist)

	got, ok := store.Get("t1")
	require.True(t, ok)
	assert.Equal(t, report(), got)
	_, ok = store.Get("bad")
	assert.False(t, ok)
}

func TestTelemetryHydrateFailureStartsEmpty(t *testing.T) {
	persist := newMemoryPersistence()
	persist.findErr = errors.New("disk gone")

	store := snapshot.NewTelemetry(t.Context(), persist)

	_, ok := store.Get("t1")
	assert.False(t, ok)
}

func TestTelemetryForgetDropsTheReportAndItsRow(t *testing.T) {
	persist := newMemoryPersistence()
	store := snapshot.NewTelemetry(t.Context(), persist)
	store.Set(t.Context(), "t1", report())

	store.Forget(t.Context(), "t1")

	_, ok := store.Get("t1")
	assert.False(t, ok)
	assert.Empty(t, persist.rows)
}

func TestTelemetryKeepsTheReportWhenPersistenceFails(t *testing.T) {
	persist := newMemoryPersistence()
	persist.saveErr = errors.New("disk full")
	persist.deleteErr = errors.New("disk full")
	store := snapshot.NewTelemetry(t.Context(), persist)

	store.Set(t.Context(), "t1", report())
	_, held := store.Get("t1")
	store.Forget(t.Context(), "t1")
	_, gone := store.Get("t1")

	assert.True(t, held)
	assert.False(t, gone)
}
