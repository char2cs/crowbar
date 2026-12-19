package revive_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	"github.com/stretchr/testify/require"
)

func TestPlanDeliveryOfADisabledProviderFails(t *testing.T) {
	w := world.New(t, "claude")
	disabled := errors.New("provider disabled")
	w.Providers.Err = disabled

	_, err := w.Prompt.PlanDelivery(t.Context(), world.ThreadID, "codex")

	require.ErrorIs(t, err, disabled)
}
