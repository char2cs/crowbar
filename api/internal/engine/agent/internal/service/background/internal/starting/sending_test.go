package starting_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/background/internal/starting"
)

func TestStartingSend_ARepeatedKeyDeliversOnceAndKeepsTheTime(t *testing.T) {
	w := newWorld()
	id, err := w.chats.Start(t.Context(), order())
	require.NoError(t, err)

	require.NoError(t, w.chats.Send(t.Context(), owner, id, "answers", "again", time.Minute))
	require.NoError(t, w.chats.Send(t.Context(), owner, id, "answers", "again", time.Minute))

	assert.Equal(t, []string{"look", "again"}, w.sent)
	assert.Equal(t, []time.Duration{time.Hour, time.Minute}, w.armed)
}

func TestStartingSend_IsForTheChatsTheExtensionStarted(t *testing.T) {
	tests := []struct {
		name  string
		owner extension.ID
		want  error
	}{
		{name: "its own", owner: owner},
		{name: "another extension's", owner: "board", want: starting.ErrNotOwned},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld()
			id, err := w.chats.Start(t.Context(), order())
			require.NoError(t, err)

			err = w.chats.Send(t.Context(), tc.owner, id, "answers", "again", 0)

			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestStartingSend_ARepeatAfterACrashDeliversAndKeepsALimit(t *testing.T) {
	w := newWorld()
	id, err := w.chats.Start(t.Context(), order())
	require.NoError(t, err)
	require.NoError(t, w.chats.Send(t.Context(), owner, id, "answers", "again", time.Minute))
	w.cutOff(t, id.String())

	require.NoError(t, w.chats.Send(t.Context(), owner, id, "answers", "again", time.Minute))

	assert.Equal(t, []string{"look", "again", "again"}, w.sent)
	assert.Equal(t, []time.Duration{time.Hour, time.Minute, time.Minute}, w.armed)
}

func TestStartingSend_NothingIsSentThatHasNoLimit(t *testing.T) {
	w := newWorld()
	id, err := w.chats.Start(t.Context(), order())
	require.NoError(t, err)
	w.unarmable = errors.New("boom")

	err = w.chats.Send(t.Context(), owner, id, "answers", "again", time.Minute)

	require.ErrorIs(t, err, w.unarmable)
	assert.Equal(t, []string{"look"}, w.sent)
}

func TestStartingSend_ABusyChatIsRefusedAndKeepsItsLimit(t *testing.T) {
	w := newWorld()
	id, err := w.chats.Start(t.Context(), order())
	require.NoError(t, err)
	w.states[id.String()] = background.StateWorking

	err = w.chats.Send(t.Context(), owner, id, "answers", "again", time.Minute)

	require.ErrorIs(t, err, submission.ErrBusy)
	assert.Equal(t, []time.Duration{time.Hour}, w.armed)
}
