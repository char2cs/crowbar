package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

func TestSendWhileWorkIsOpenIsBusy(t *testing.T) {
	cases := []struct {
		name string
		seed func(*world, *testing.T)
	}{
		{"a running turn", (*world).runningTurn},
		{"a prompt waiting for its receipt", (*world).pendingReceipt},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.screens.screen = prompt.Screen{Text: "draft", BracketedPaste: true}
			tc.seed(w, t)

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.ErrorIs(t, err, prompt.ErrBusy)
			assert.Empty(t, w.spawner.inputs)
		})
	}
}
