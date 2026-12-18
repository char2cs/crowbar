package edit_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/edit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func title(
	text string,
	source string,
) edit.SetTitle {
	return edit.SetTitle{ThreadID: fixture.ThreadID, Title: text, Source: source}
}

func TestRecordSetTitle(t *testing.T) {
	tests := []struct {
		name   string
		steps  []edit.SetTitle
		title  string
		locked bool
	}{
		{"auto title stays unlocked", []edit.SetTitle{title("Auto", "model")}, "Auto", false},
		{"user title locks", []edit.SetTitle{title("Mine", "user")}, "Mine", true},
		{"auto after auto replaces", []edit.SetTitle{title("A", "model"), title("B", "model")}, "B", false},
		{"user after user replaces", []edit.SetTitle{title("Mine", "user"), title("Again", "user")}, "Again", true},
		{"user after auto locks", []edit.SetTitle{title("Auto", "model"), title("Mine", "user")}, "Mine", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := fixture.Open(t)
			h.Create(t, fixture.ThreadID, fixture.SpaceID)
			got := applyAll(t, h, tc.steps)

			assert.Equal(t, tc.title, got.Title)
			assert.Equal(t, tc.locked, got.TitleLocked)
		})
	}
}

func TestRecordSetTitle_ALockedTitleRejectsAutomaticSources(t *testing.T) {
	h := fixture.Open(t)
	h.Create(t, fixture.ThreadID, fixture.SpaceID)
	_, err := h.Records.Apply(t.Context(), title("Mine", "user"))
	require.NoError(t, err)

	_, err = h.Records.Apply(t.Context(), title("Auto", "model"))

	require.ErrorIs(t, err, asynxModels.ErrValidation)
	kept, getErr := h.Records.Get(t.Context(), fixture.ThreadID)
	require.NoError(t, getErr)
	assert.Equal(t, "Mine", kept.Title)
}

func applyAll(
	t *testing.T,
	h fixture.Harness,
	steps []edit.SetTitle,
) (
	last record.Record,
) {
	t.Helper()
	for _, step := range steps {
		applied, err := h.Records.Apply(t.Context(), step)
		require.NoError(t, err)
		last = applied
	}
	return last
}
