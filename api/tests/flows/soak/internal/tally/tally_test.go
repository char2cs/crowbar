package tally_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/cycle"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/tally"
)

func returning(
	result error,
) func(
	ctx context.Context,
	flow harness.Flow,
) error {
	return func(
		context.Context,
		harness.Flow,
	) error {
		return result
	}
}

func liveRun(
	t *testing.T,
) context.Context {
	t.Helper()
	return t.Context()
}

func endedRun(
	t *testing.T,
) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return ctx
}

func TestTallyCountsEachRunByItsOutcome(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name   string
		ctxOf  func(t *testing.T) context.Context
		result error
		want   tally.Count
	}{
		{name: "success", ctxOf: liveRun, want: tally.Count{Name: "git", Done: 1}},
		{name: "failure", ctxOf: liveRun, result: boom, want: tally.Count{Name: "git", Failed: 1}},
		{name: "success at the end", ctxOf: endedRun, want: tally.Count{Name: "git", Done: 1}},
		{name: "cut off by the end", ctxOf: endedRun, result: boom, want: tally.Count{Name: "git"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := tt.ctxOf(t)
			record := &tally.Tally{}
			wrapped := record.Wrap([]cycle.Cycle{{Name: "git", Run: returning(tt.result)}})

			err := wrapped[0].Run(ctx, harness.Flow{})

			require.ErrorIs(t, err, tt.result)
			assert.Equal(t, []tally.Count{tt.want}, record.Counts())
		})
	}
}

func TestTallyReportsThePaceAndEveryKind(t *testing.T) {
	record := &tally.Tally{}
	wrapped := record.Wrap([]cycle.Cycle{{Name: "thread", Run: returning(nil)}, {Name: "tree", Run: returning(nil)}})
	require.NoError(t, wrapped[0].Run(t.Context(), harness.Flow{}))
	var report bytes.Buffer

	require.NoError(t, record.WriteReport(&report, 2*time.Hour, 100*time.Millisecond))

	assert.Equal(t, "soak: duration 2h0m0s, pace 100ms\nsoak: thread done 1, failed 0\nsoak: tree done 0, failed 0\n", report.String())
}
