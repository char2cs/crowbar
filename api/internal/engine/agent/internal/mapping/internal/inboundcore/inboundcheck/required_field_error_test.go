package inboundcheck_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore/inboundcheck"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequiredFieldError(t *testing.T) {
	err := error(&inboundcheck.RequiredFieldError{Descriptor: "probe", Event: "idle", Channel: "hooks", Field: "session_id"})

	var missing *inboundcheck.RequiredFieldError
	require.ErrorIs(t, err, inboundcheck.ErrRequiredFieldMissing)
	require.True(t, errors.As(err, &missing))
	assert.Equal(t, "session_id", missing.Field)
	assert.Contains(t, err.Error(), `descriptor "probe" event "idle" channel "hooks" field "session_id"`)
}
