package renamer_test

import (
	"testing"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type renameStep struct{ title, source string }

func renameAll(
	t *testing.T,
	w fixture.World,
	steps []renameStep,
) {
	t.Helper()
	for _, s := range steps {
		require.NoError(t, w.Threads.Rename(t.Context(), fixture.ThreadID, s.title, s.source))
	}
}

func TestThreadsRename(t *testing.T) {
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
			w := fixture.NewWorld(t)
			w.Pending(t, fixture.ThreadID)
			renameAll(t, w, tc.steps)

			record, err := w.Threads.Get(t.Context(), fixture.ThreadID)

			require.NoError(t, err)
			assert.Equal(t, tc.title, record.Title)
			assert.Equal(t, tc.locked, record.TitleLocked)
		})
	}
}

func TestThreadsRename_AMissingThread(t *testing.T) {
	w := fixture.NewWorld(t)

	err := w.Threads.Rename(t.Context(), "missing", "x", "user")

	require.ErrorIs(t, err, modelrecord.ErrNotFound)
}
