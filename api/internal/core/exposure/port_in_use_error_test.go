package exposure_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/exposure"
)

func TestPortInUseError_ReadsAsTheUserFacingText(t *testing.T) {
	assert.EqualError(t, exposure.ErrPortInUse, "That port is already in use. Pick another.")
}

func TestPortInUseError_MatchesThroughWrapping(t *testing.T) {
	wrapped := fmt.Errorf("enable: %w", exposure.ErrPortInUse)

	assert.ErrorIs(t, wrapped, exposure.ErrPortInUse)
}
