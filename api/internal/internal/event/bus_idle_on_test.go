//go:build testhooks

package event

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/option"
)

func TestBindBusIdle(t *testing.T) {
	built := openBus(t, testEnv(t)).Layers
	var idles, rests option.BusIdle

	bindBusIdle(nil, built.Bus)
	bindBusIdle(func(
		idle option.BusIdle,
		rest option.BusIdle,
	) {
		idles, rests = idle, rest
	}, built.Bus)

	require.NotNil(t, idles)
	require.NotNil(t, rests)
	require.NoError(t, idles(t.Context()))
	require.NoError(t, rests(t.Context()))
}
