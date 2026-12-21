package spawnrun_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun"
)

func TestFailureDetail(t *testing.T) {
	plain := errors.New("boom")
	tests := []struct {
		name string
		Err  error
		want string
	}{
		{name: "plain error", Err: plain, want: "boom"},
		{name: "wrapped plain error", Err: errors.Join(plain), want: plain.Error()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, spawnrun.FailureDetail(tc.Err))
		})
	}
}
