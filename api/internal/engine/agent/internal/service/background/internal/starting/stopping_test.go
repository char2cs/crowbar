package starting_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/claim"
)

func TestStartingStop_HaltsTheChatOfTheKey(t *testing.T) {
	w := newWorld()
	id, err := w.chats.Start(t.Context(), order())
	require.NoError(t, err)

	require.NoError(t, w.chats.Stop(t.Context(), owner, "run-1"))

	assert.Equal(t, []string{id.String() + " stopped"}, w.halted)
}

func TestStartingStop_AChatThatNeverSentItsMessageEndsStopped(t *testing.T) {
	tests := []struct {
		name  string
		crash crash
	}{
		{name: "made and not begun", crash: afterMaking},
		{name: "begun and not sent", crash: afterReadying},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld()
			id := claim.New(nil, nil, nil).Thread(owner, "run-1")
			tc.crash(t, w, id)

			require.NoError(t, w.chats.Stop(t.Context(), owner, "run-1"))

			assert.Equal(t, record.StateReady, w.only(t).State)
			st, err := w.history.State(t.Context(), id)
			require.NoError(t, err)
			sent, ok := st.LastPrompt()
			require.True(t, ok)
			assert.Equal(t, "stopped", sent.Reason)
			_, err = w.chats.Start(t.Context(), order())
			require.NoError(t, err)
			assert.Empty(t, w.sent)
		})
	}
}

func TestStartingStop_AKeyWithoutAChatStartsNone(t *testing.T) {
	w := newWorld()
	require.NoError(t, w.chats.Stop(t.Context(), owner, "run-1"))

	_, err := w.chats.Start(t.Context(), order())

	require.ErrorIs(t, err, claim.ErrCancelled)
	assert.Empty(t, w.records.rows)
}

func TestStartingHaltOwned_EndsOnlyThisExtensionsBusyChats(t *testing.T) {
	w := newWorld()
	w.records.rows = map[string]record.Record{
		"busy":    {ID: "busy", Background: true, CreatedBy: owner.String(), State: record.StateReady},
		"waiting": {ID: "waiting", Background: true, CreatedBy: owner.String(), State: record.StateReady},
		"quiet":   {ID: "quiet", Background: true, CreatedBy: owner.String(), State: record.StateReady},
		"other":   {ID: "other", Background: true, CreatedBy: "board", State: record.StateReady},
		"mine":    {ID: "mine", State: record.StateReady},
		"thread":  {ID: "thread", CreatedBy: owner.String(), State: record.StateReady},
	}
	w.states = map[string]background.State{
		"busy": background.StateWorking, "waiting": background.StateWaiting, "quiet": background.StateQuiet,
		"other": background.StateWorking, "mine": background.StateWorking, "thread": background.StateWorking,
	}

	require.NoError(t, w.chats.HaltOwned(t.Context(), owner))

	assert.ElementsMatch(t, []string{"busy extension_off", "waiting extension_off"}, w.halted)
}
