package edit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

func TestWritingSetSurface_ShowsTheNativeViewAndReportsItsTerminal(t *testing.T) {
	recorded := &edits{}
	runners := table.NewTable[runnerexit.Exit]()
	require.NoError(t, runners.Add(model.Runner{ID: "r1", CurrentChatID: "t1", TerminalSession: "s1"}))
	writer := newWriter(recorded, runners)

	shown, showErr := writer.SetSurface(t.Context(), "t1", model.SurfaceTerminal)
	hidden, hideErr := writer.SetSurface(t.Context(), "t1", model.SurfaceChat)

	require.NoError(t, showErr)
	require.NoError(t, hideErr)
	assert.Equal(t, "s1", shown)
	assert.Empty(t, hidden)
	assert.Equal(t, []string{"surface " + model.SurfaceTerminal, "show t1", "surface " + model.SurfaceChat, "hide t1"}, recorded.done)
}
