package interrupt_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/interrupt"
)

func TestStopInterruptFuncFor(t *testing.T) {
	var seen model.Runner
	interruptValue := func(context.Context) {}
	f := interrupt.StopInterruptFunc(func(
		_ context.Context,
		runner model.Runner,
	) func(context.Context) {
		seen = runner
		return interruptValue
	})
	got := f.For(context.Background(), model.Runner{ID: "r1"})
	require.NotNil(t, got)
	require.Equal(t, "r1", seen.ID)
}
