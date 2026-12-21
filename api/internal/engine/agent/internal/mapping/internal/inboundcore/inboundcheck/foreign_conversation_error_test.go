package inboundcheck_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore/inboundcheck"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestForeignConversationError(t *testing.T) {
	err := error(&inboundcheck.ForeignConversationError{Field: "transcript_path"})

	var foreign *inboundcheck.ForeignConversationError
	require.ErrorIs(t, err, inboundcheck.ErrForeignConversation)
	require.True(t, errors.As(err, &foreign))
	assert.Equal(t, "transcript_path", foreign.Field)
	assert.Contains(t, err.Error(), `missing "transcript_path"`)
}
