package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestRejection_NamesTheKeyAndTheReason(t *testing.T) {
	err := contribution.Rejection{Key: "contributes.views[0].for", Reason: "is required"}

	require.ErrorIs(t, err, contribution.ErrRejected)
	assert.Equal(t, "bad contribution: contributes.views[0].for: is required", err.Error())
}
