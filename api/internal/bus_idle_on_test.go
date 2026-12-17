//go:build testhooks

package internal

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBindBusIdle(t *testing.T) {
	built := fullLayers(t)
	var bound BusIdle

	bindBusIdle(nil, built.bus)
	bindBusIdle(func(idle BusIdle) { bound = idle }, built.bus)

	require.NotNil(t, bound)
	require.NoError(t, bound(t.Context()))
}
