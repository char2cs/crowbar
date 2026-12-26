package testkit_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/testkit"
)

func TestRecordedSleeperSleep(t *testing.T) {
	tests := []struct {
		name  string
		calls []int
	}{
		{name: "none", calls: nil},
		{name: "in order", calls: []int{5, 20, 1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sleeper := &testkit.RecordedSleeper{}
			sleepAll(sleeper, tc.calls)
			require.Equal(t, tc.calls, sleeper.Slept)
		})
	}
}

func sleepAll(
	sleeper *testkit.RecordedSleeper,
	calls []int,
) {
	for _, ms := range calls {
		sleeper.Sleep(context.Background(), ms)
	}
}
