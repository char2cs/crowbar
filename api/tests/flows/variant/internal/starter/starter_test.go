package starter_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/starter"
)

func newSpec(t *testing.T) engine.Spec {
	t.Helper()
	home, err := sandbox.NewHome(t.Context(), t.TempDir(), testkit.PathsBinary(t))
	require.NoError(t, err)
	return engine.Spec{Home: home}
}

func TestStarterStartsStubEnginesAtTheGivenAddress(t *testing.T) {
	s := &starter.Starter{Health: errors.New("late")}
	_, err := s.Start(context.Background(), newSpec(t), "unix:///a")
	require.NoError(t, err)
	require.Equal(t, "unix:///a", s.Engines[0].Address())
	require.Equal(t, 1, s.Started())
	require.Len(t, s.Specs, 1)
}

func TestStarterFailures(t *testing.T) {
	errStart := errors.New("start")
	tests := []struct {
		name    string
		starter *starter.Starter
		prior   int
		wantErr error
	}{
		{"configured start error", &starter.Starter{StartErr: errStart}, 0, errStart},
		{"fails after the allowed starts", &starter.Starter{FailAfter: 1}, 1, starter.ErrStartFailed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			startPrior(t, tc.starter, tc.prior)
			_, err := tc.starter.Start(context.Background(), newSpec(t), "a")
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func startPrior(
	t *testing.T,
	s *starter.Starter,
	count int,
) {
	t.Helper()
	for range count {
		_, err := s.Start(context.Background(), newSpec(t), "a")
		require.NoError(t, err)
	}
}
