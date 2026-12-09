package lifecycle_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestFailureDetail(t *testing.T) {
	plain := errors.New("boom")
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "plain error", err: plain, want: "boom"},
		{name: "wrapped plain error", err: errors.Join(plain), want: plain.Error()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, lifecycle.FailureDetail(tc.err))
		})
	}
}
