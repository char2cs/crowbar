package thread_test

import (
	"testing"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func title(
	text string,
	source string,
) thread.RecordSetTitle {
	return thread.RecordSetTitle{ThreadID: threadID, Title: text, Source: source}
}

func TestRecordSetTitle(t *testing.T) {
	tests := []struct {
		name   string
		steps  []thread.RecordSetTitle
		title  string
		locked bool
	}{
		{"auto title stays unlocked", []thread.RecordSetTitle{title("Auto", "model")}, "Auto", false},
		{"user title locks", []thread.RecordSetTitle{title("Mine", "user")}, "Mine", true},
		{"auto after auto replaces", []thread.RecordSetTitle{title("A", "model"), title("B", "model")}, "B", false},
		{"user after user replaces", []thread.RecordSetTitle{title("Mine", "user"), title("Again", "user")}, "Again", true},
		{"user after auto locks", []thread.RecordSetTitle{title("Auto", "model"), title("Mine", "user")}, "Mine", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := open(t)
			h.create(t, threadID, spaceID)
			got := h.applyAll(t, tc.steps)

			assert.Equal(t, tc.title, got.Title)
			assert.Equal(t, tc.locked, got.TitleLocked)
		})
	}
}

func TestRecordSetTitle_ALockedTitleRejectsAutomaticSources(t *testing.T) {
	h := open(t)
	h.create(t, threadID, spaceID)
	_, err := h.records.Apply(t.Context(), title("Mine", "user"))
	require.NoError(t, err)

	_, err = h.records.Apply(t.Context(), title("Auto", "model"))

	require.ErrorIs(t, err, asynxModels.ErrValidation)
	kept, getErr := h.records.Get(t.Context(), threadID)
	require.NoError(t, getErr)
	assert.Equal(t, "Mine", kept.Title)
}

func (h harness) applyAll(
	t *testing.T,
	steps []thread.RecordSetTitle,
) (
	last thread.Record,
) {
	t.Helper()
	for _, step := range steps {
		applied, err := h.records.Apply(t.Context(), step)
		require.NoError(t, err)
		last = applied
	}
	return last
}
