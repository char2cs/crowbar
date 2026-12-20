//go:build testhooks

package internal

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/option"
)

func TestBindBusIdle(t *testing.T) {
	opened, err := openStack(t.Context(), testEnv(t), stepsThrough(t, "bus"))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, opened.close(context.Background())) })
	built := opened.layers
	var bound option.BusIdle

	bindBusIdle(nil, built.bus)
	bindBusIdle(func(idle option.BusIdle) { bound = idle }, built.bus)

	require.NotNil(t, bound)
	require.NoError(t, bound(t.Context()))
}
