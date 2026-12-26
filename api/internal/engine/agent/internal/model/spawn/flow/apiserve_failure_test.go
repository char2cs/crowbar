package flow_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"
)

func TestApiserveFailureNamesAndUnwrapsItsCause(t *testing.T) {
	cause := errors.New("handshake refused")
	err := &flow.ApiserveFailure{Cause: cause}
	require.EqualError(t, err, "lifecycle: spawn runner: api connect: handshake refused")
	require.ErrorIs(t, err, cause)
}
