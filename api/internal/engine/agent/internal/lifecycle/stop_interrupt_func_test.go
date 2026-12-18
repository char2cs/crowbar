package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func TestStopInterruptFuncFor(t *testing.T) {
	var seen session.Runner
	interrupt := func(context.Context) {}
	f := lifecycle.StopInterruptFunc(func(
		_ context.Context,
		runner session.Runner,
	) func(context.Context) {
		seen = runner
		return interrupt
	})
	got := f.For(context.Background(), session.Runner{ID: "r1"})
	require.NotNil(t, got)
	require.Equal(t, "r1", seen.ID)
}
