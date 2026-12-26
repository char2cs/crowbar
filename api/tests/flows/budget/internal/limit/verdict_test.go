package limit_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"

	"github.com/stretchr/testify/require"
)

const mib = 1 << 20

func TestVerdict(t *testing.T) {
	tests := []struct {
		name    string
		verdict limit.Verdict
		wantErr string
		says    string
	}{
		{name: "under", verdict: limit.Timed(limit.SlotFooter(), millis(10, 20, 30), nil), says: "ok   new-thread footer slot"},
		{name: "exactly the limit", verdict: limit.Timed(limit.SlotFooter(), millis(150), nil), says: "observed 150ms"},
		{name: "over", verdict: limit.Timed(limit.SlotFooter(), millis(151), nil), wantErr: "over the 150ms budget", says: "FAIL"},
		{name: "the maximum counts where no percentile is named", verdict: limit.Timed(limit.ColdStart(), millis(1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 401), nil), wantErr: "max is 401ms", says: "max of 20"},
		{name: "no samples", verdict: limit.Timed(limit.ColdStart(), nil, nil), wantErr: limit.ErrNoSamples.Error(), says: "of 0"},
		{name: "a named test that passed judges itself", verdict: limit.Verdict{Row: limit.Migration(), Observed: int64(time.Minute), Count: 1, Judged: true}, says: "ok"},
		{name: "a failed measurement", verdict: limit.Verdict{Row: limit.ColdStart(), Failure: limit.ErrNotDedicated}, wantErr: limit.ErrNotDedicated.Error(), says: "FAIL"},
		{name: "a measurement cut short", verdict: limit.Timed(limit.SlotFooter(), millis(1, 2), limit.ErrNoFakes), wantErr: limit.ErrNoFakes.Error(), says: "FAIL"},
		{name: "memory under", verdict: limit.Sized(limit.IdleExtensions(), 9*mib, "a"), says: "observed 9.00 MiB     limit 10.00 MiB"},
		{name: "memory over", verdict: limit.Sized(limit.IdleExtensions(), 11*mib, "loaded"), wantErr: "over the 10.00 MiB budget", says: "(loaded)"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requireOutcome(t, tc.verdict.Err(), tc.wantErr)
			require.Contains(t, tc.verdict.String(), tc.says)
		})
	}
}

func requireOutcome(
	t *testing.T,
	err error,
	want string,
) {
	t.Helper()
	if want == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorContains(t, err, want)
}
