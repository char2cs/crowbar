package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestSpawnTeardownTeardown(t *testing.T) {
	cause := errors.New("spawn failed")
	tests := []struct {
		name string
		err  error
	}{
		{name: "terminates and returns the cause"},
		{name: "terminal already gone", err: port.ErrTerminalSessionNotFound},
		{name: "terminate failure is only logged", err: errors.New("x")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			term := &fakeTerminal{err: tc.err}
			got := lifecycle.NewSpawnTeardown(term, newConns()).Teardown(context.Background(), "t1", "r1", "s1", cause)
			require.ErrorIs(t, got, cause)
			require.Equal(t, []string{"s1"}, term.terminate)
		})
	}
}
