package disrupt_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/disrupt"
)

func TestNewScheduleIsDeterministicPerSeed(t *testing.T) {
	first := disrupt.NewSchedule(42, 5, time.Second)
	require.Equal(t, first, disrupt.NewSchedule(42, 5, time.Second))
	require.NotEqual(t, first.Gaps, disrupt.NewSchedule(43, 5, time.Second).Gaps)
	require.Len(t, first.Gaps, 5)
	for _, gap := range first.Gaps {
		require.GreaterOrEqual(t, gap, time.Millisecond)
		require.LessOrEqual(t, gap, time.Second+time.Millisecond)
	}
}

func TestScheduleStringPrintsTheSeedThatReplaysIt(t *testing.T) {
	schedule := disrupt.NewSchedule(7, 2, time.Second)
	require.Contains(t, schedule.String(), "CROWBAR_STORM_SEED=7")
}

func lookupIn(
	env map[string]string,
) func(string) string {
	return func(
		name string,
	) string {
		return env[name]
	}
}

func freshSeed() uint64 {
	return 99
}

func TestSeedFrom(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    uint64
		wantErr error
	}{
		{name: "unset draws a fresh seed", want: 99},
		{name: "set is used as given", env: map[string]string{disrupt.EnvSeed: " 1234 "}, want: 1234},
		{name: "not a number is refused", env: map[string]string{disrupt.EnvSeed: "abc"}, wantErr: disrupt.ErrBadSeed},
		{name: "negative is refused", env: map[string]string{disrupt.EnvSeed: "-1"}, wantErr: disrupt.ErrBadSeed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := disrupt.SeedFrom(lookupIn(tc.env), freshSeed)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}
