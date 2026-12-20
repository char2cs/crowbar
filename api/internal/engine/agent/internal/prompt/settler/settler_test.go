package settler_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/settle"
)

func pendingOn(
	t *testing.T,
	w *world.World,
	runnerID string,
) {
	t.Helper()
	w.Append(t, ledger.KindUserMessage, "U-1", prompt.UserMessage{
		RequestID: world.RequestA, Text: "hello", Origin: prompt.OriginCrowbar,
		Delivery: prompt.DeliveryRestart, RunnerID: runnerID,
	})
}

func TestSettlerOrphanedSettlesPromptsOfRunnersThatAreGone(t *testing.T) {
	tests := []struct {
		name       string
		runnerID   string
		wantStatus prompt.PromptStatus
	}{
		{"live runner keeps it pending", world.RunnerOne, prompt.PromptStatusPending},
		{"gone runner settles it", "gone", prompt.PromptStatusSettled},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			pendingOn(t, w, tc.runnerID)
			settler := settle.New(settle.Deps{Ledger: w.Ledger, Runners: w.Live, Launches: w.Live})

			st, err := settler.Orphaned(t.Context(), world.ThreadID)

			require.NoError(t, err)
			got, ok := st.Receipt(world.RequestA)
			require.True(t, ok)
			assert.Equal(t, tc.wantStatus, got.Status)
		})
	}
}

func TestSettlerOrphanedSparesARunnerThatIsStillLaunching(t *testing.T) {
	w := world.New(t, "claude")
	pendingOn(t, w, "booting")
	end := w.Live.BeginLaunch("booting")
	defer end()
	settler := settle.New(settle.Deps{Ledger: w.Ledger, Runners: w.Live, Launches: w.Live})

	st, err := settler.Orphaned(t.Context(), world.ThreadID)

	require.NoError(t, err)
	assert.Len(t, st.PendingPrompts(), 1)
}
