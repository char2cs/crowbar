package starting_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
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
