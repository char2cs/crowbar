package lifecycle_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestNewRefusesUnboundDependencies(t *testing.T) {
	_, err := lifecycle.New(lifecycle.Deps{})
	require.ErrorContains(t, err, "is not bound")
}
