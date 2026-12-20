package staged_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

func TestSetSelectionDividesTheChatOnlyAfterItsFirstTurn(t *testing.T) {
	cases := []struct {
		name  string
		seed  func(*world.World, *testing.T)
		kinds int
	}{
		{"before any turn", (*world.World).Untouched, 0},
		{"after a turn", (*world.World).Turned, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.Offers.ModelList = []string{"m1"}
			w.Offers.EffortList = []string{"low"}
			tc.seed(w, t)
			before := w.State(t).Head()

			require.NoError(t, w.Prompt.SetSelection(t.Context(), world.ThreadID, "m1", "low"))

			assert.Equal(t, before+int64(tc.kinds), w.State(t).Head())
		})
	}
}
