package broker_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
)

func TestSystemBackend(t *testing.T) {
	require.NotNil(t, broker.SystemBackend())
}
