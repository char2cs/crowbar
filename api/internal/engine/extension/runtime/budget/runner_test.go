package budget_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

func TestExpired(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "the wall clock stop", err: budget.ErrWallClock, want: true},
		{name: "a passed deadline", err: fmt.Errorf("call: %w", context.DeadlineExceeded), want: true},
		{name: "the cpu budget", err: budget.ErrCPUBudget},
		{name: "any other error", err: errors.New("trap")},
		{name: "no error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, budget.Expired(tt.err))
		})
	}
}
