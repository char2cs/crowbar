package thread_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRows_AnUndecodableRowFailsTheRead(t *testing.T) {
	h := open(t)
	_, err := h.db.ExecContext(t.Context(), "INSERT INTO thread_records (id, space_id, data) VALUES ('bad', 's1', 'not json')")
	require.NoError(t, err)

	_, getErr := h.records.Get(t.Context(), "bad")
	_, listErr := h.records.List(t.Context())

	require.ErrorContains(t, getErr, "decode")
	require.ErrorContains(t, listErr, "decode")
}
