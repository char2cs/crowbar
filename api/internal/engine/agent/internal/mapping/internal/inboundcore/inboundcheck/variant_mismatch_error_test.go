package inboundcheck_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore/inboundcheck"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVariantMismatchError(t *testing.T) {
	err := error(&inboundcheck.VariantMismatchError{
		Descriptor: "probe",
		Event:      "idle",
		Channel:    "hooks",
		When:       map[string][]string{"message": {"waiting for input"}},
	})

	var mismatch *inboundcheck.VariantMismatchError
	require.ErrorIs(t, err, inboundcheck.ErrVariantMismatch)
	require.True(t, errors.As(err, &mismatch))
	assert.Equal(t, "idle", mismatch.Event)
	assert.Contains(t, err.Error(), `descriptor "probe" event "idle" channel "hooks"`)
}
