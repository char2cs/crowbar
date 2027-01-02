package prompt_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/require"
)

func TestPromptRetract_InADeletedThreadIsRefused(t *testing.T) {
	_, err := newPrompt(nil).Retract(t.Context(), "gone", requestID, "")

	require.ErrorIs(t, err, record.ErrDeleted)
}

func TestPromptSettleOnBoot_SettlesNothingWhenThereAreNoOrphans(t *testing.T) {
	require.NoError(t, newPrompt(nil).SettleOnBoot(t.Context()))
}
