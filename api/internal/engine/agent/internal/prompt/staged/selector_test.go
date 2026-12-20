package staged_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

func TestSetSelectionStoresTheSelectionOfAnUntouchedThread(t *testing.T) {
	w := world.New(t, "claude")
	w.Offers.ModelList = []string{"m1"}
	w.Offers.EffortList = []string{"low"}

	require.NoError(t, w.Prompt.SetSelection(t.Context(), world.ThreadID, "m1", "low"))

	record := w.Records.Rows[world.ThreadID]
	assert.Equal(t, "m1", record.Model)
	assert.Equal(t, "low", record.Effort)
}
