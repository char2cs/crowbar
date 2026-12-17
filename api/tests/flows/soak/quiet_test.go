package soak_test

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak"
)

func TestQuietWrapKeepsTheCyclesAndTheirNames(t *testing.T) {
	var ran atomic.Int64
	var quiet soak.Quiet
	cycles := []soak.Cycle{
		{Name: "one", Run: func(context.Context, soak.Flow) error { ran.Add(1); return nil }},
		{Name: "two", Run: func(context.Context, soak.Flow) error { ran.Add(10); return nil }},
	}

	wrapped := quiet.Wrap(cycles)

	require.Len(t, wrapped, 2)
	for _, cycle := range wrapped {
		require.NoError(t, cycle.Run(t.Context(), soak.Flow{}))
	}
	assert.Equal(t, "one", wrapped[0].Name)
	assert.Equal(t, "two", wrapped[1].Name)
	assert.Equal(t, int64(11), ran.Load())
}
