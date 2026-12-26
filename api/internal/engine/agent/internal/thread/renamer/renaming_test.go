package renamer_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/renamer"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"
)

const threadID = "t1"

type memory struct {
	rows map[string]record.Record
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

type runners map[string]string

func (r runners) ByRunner(
	runnerID string,
) (
	model.Runner,
	bool,
) {
	threadID, ok := r[runnerID]
	return model.Runner{ID: runnerID, CurrentChatID: threadID}, ok
}

type renameStep struct{ title, source string }

func TestRenamerRename(t *testing.T) {
	tests := []struct {
		name   string
		steps  []renameStep
		title  string
		locked bool
	}{
		{"user locks", []renameStep{{"Mine", "user"}}, "Mine", true},
		{"an unknown source is the user", []renameStep{{"Mine", ""}}, "Mine", true},
		{"empty title is ignored", []renameStep{{"", "user"}}, "", false},
		{"derived fills an empty title", []renameStep{{"Auto", "derived"}}, "Auto", false},
		{"derived never replaces a title", []renameStep{{"Mine", "user"}, {"Auto", "derived"}}, "Mine", true},
		{"agent replaces an unlocked title", []renameStep{{"A", "agent"}, {"B", "agent"}}, "B", false},
		{"agent never replaces a locked title", []renameStep{{"Mine", "user"}, {"B", "agent"}}, "Mine", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			records := newMemory(record.Record{ID: threadID})
			renaming := renamer.New(renamer.Deps{Records: records})
			apply(t, renaming, tc.steps)

			got, err := records.Get(t.Context(), threadID)

			require.NoError(t, err)
			assert.Equal(t, tc.title, got.Title)
			assert.Equal(t, tc.locked, got.TitleLocked)
		})
	}
}

func apply(
	t *testing.T,
	renaming renamer.Renamer,
	steps []renameStep,
) {
	t.Helper()
	for _, step := range steps {
		require.NoError(t, renaming.Rename(t.Context(), threadID, step.title, step.source))
	}
}

func TestRenamerRename_AMissingThread(t *testing.T) {
	renaming := renamer.New(renamer.Deps{Records: newMemory()})

	err := renaming.Rename(t.Context(), "missing", "x", "user")

	require.ErrorIs(t, err, record.ErrNotFound)
}

func TestRenamerRenameByRunner_RenamesTheRunnersThread(t *testing.T) {
	records := newMemory(record.Record{ID: threadID})
	renaming := renamer.New(renamer.Deps{Records: records, Runners: runners{"r1": threadID}})

	require.NoError(t, renaming.RenameByRunner(t.Context(), "r1", "Named", "agent"))

	got, err := records.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, "Named", got.Title)
}

func TestRenamerRenameByRunner_ARunnerThatIsNotLive(t *testing.T) {
	renaming := renamer.New(renamer.Deps{Records: newMemory(), Runners: runners{}})

	err := renaming.RenameByRunner(t.Context(), "gone", "x", "agent")

	require.ErrorIs(t, err, record.ErrNoLiveRunner)
}
