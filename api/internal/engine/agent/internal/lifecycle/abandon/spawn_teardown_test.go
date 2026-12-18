package abandon_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/abandon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/connfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/processfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func TestSpawnTeardownTeardown(t *testing.T) {
	cause := errors.New("spawn failed")
	tests := []struct {
		name string
		Err  error
	}{
		{name: "terminates and returns the cause"},
		{name: "terminal already gone", Err: port.ErrTerminalSessionNotFound},
		{name: "terminate failure is only logged", Err: errors.New("x")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			term := &processfix.FakeTerminal{Err: tc.Err}
			got := abandon.NewSpawnTeardown(term, connfix.NewConns()).Teardown(context.Background(), "t1", "r1", "s1", cause)
			require.ErrorIs(t, got, cause)
			require.Equal(t, []string{"s1"}, term.Terminate)
		})
	}
}
