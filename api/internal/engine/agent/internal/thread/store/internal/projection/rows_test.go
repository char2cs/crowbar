package projection_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/require"
)

func TestRows_AnUndecodableRowFailsTheRead(t *testing.T) {
	h := fixture.Open(t)
	_, err := h.DB.ExecContext(t.Context(), "INSERT INTO thread_records (id, space_id, data) VALUES ('bad', 's1', 'not json')")
	require.NoError(t, err)

	_, getErr := h.Records.Get(t.Context(), "bad")
	_, listErr := h.Records.List(t.Context())

	require.ErrorContains(t, getErr, "decode")
	require.ErrorContains(t, listErr, "decode")
}
