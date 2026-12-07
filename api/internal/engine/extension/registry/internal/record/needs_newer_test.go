package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

func TestNeedsNewer_IsADistinctRefusal(t *testing.T) {
	err := record.NeedsNewer{ID: "quill"}

	require.ErrorIs(t, err, record.ErrNeedsNewer)
	assert.Equal(t, record.ExitNeedsNewer, err.Exit())
	assert.Contains(t, err.Error(), "needs a newer Crowbar: quill")
}
