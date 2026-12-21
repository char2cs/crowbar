package prompt_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/require"
)

func TestPromptSendWithSwitch_OfAnUnknownThreadFails(t *testing.T) {
	_, err := newPrompt(nil).SendWithSwitch(t.Context(), "gone", "hello", requestID, "claude", nil)

	require.ErrorIs(t, err, record.ErrDeleted)
}

func TestPromptSetSelection_OfAnUnknownThreadFails(t *testing.T) {
	err := newPrompt(nil).SetSelection(t.Context(), "gone", "model", "high")

	require.ErrorIs(t, err, record.ErrDeleted)
}
