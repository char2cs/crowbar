//go:build testhooks

package event

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/option"
)

func TestBindBusIdle(t *testing.T) {
	built := openBus(t, testEnv(t)).Layers
	var bound option.BusIdle

	bindBusIdle(nil, built.Bus)
	bindBusIdle(func(idle option.BusIdle) { bound = idle }, built.Bus)

	require.NotNil(t, bound)
	require.NoError(t, bound(t.Context()))
}
