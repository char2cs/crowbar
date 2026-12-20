//go:build testhooks

package internal

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/internal/stack"
	"github.com/char2cs/crowbar/api/internal/option"
)

func TestBindBusIdle(t *testing.T) {
	opened, err := stack.Open(t.Context(), testEnv(t), stepsThrough(t, &Container{}, "bus"))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, opened.Close(context.Background())) })
	built := opened.Layers
	var bound option.BusIdle

	bindBusIdle(nil, built.Bus)
	bindBusIdle(func(idle option.BusIdle) { bound = idle }, built.Bus)

	require.NotNil(t, bound)
	require.NoError(t, bound(t.Context()))
}
