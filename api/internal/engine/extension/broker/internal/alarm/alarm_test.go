package alarm_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/alarm"
)

const soon = 50 * time.Millisecond

func opened(t *testing.T) alarm.Timer {
	t.Helper()
	timer, err := alarm.New()
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, timer.Close()) })
	return timer
}

func firedFrom(
	timer alarm.Timer,
	due time.Time,
) {
	<-timer.Fired()
	for time.Now().Before(due) {
		<-timer.Fired()
	}
}

func TestNew_FiresAtOnceForAMomentThatIsNotAhead(t *testing.T) {
	tests := []struct {
		name string
		at   time.Time
	}{
		{"a moment ago", time.Now().Add(-time.Second)},
		{"years ago", time.Date(2001, time.January, 1, 0, 0, 0, 0, time.UTC)},
		{"the first moment of the epoch", time.Unix(0, 0)},
		{"before the epoch", time.Time{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			timer := opened(t)

			require.NoError(t, timer.Arm(tt.at))

			<-timer.Fired()
		})
	}
}

func TestNew_FiresNoEarlierThanTheMomentItWasArmedFor(t *testing.T) {
	timer := opened(t)
	at := time.Now().Add(soon).Round(0)

	require.NoError(t, timer.Arm(at))
	<-timer.Fired()

	assert.False(t, time.Now().Before(at))
}

func TestNew_ArmingAgainReplacesTheMoment(t *testing.T) {
	tests := []struct {
		name   string
		first  time.Duration
		second time.Duration
	}{
		{"with an earlier one", time.Hour, soon},
		{"with a later one", soon, 2 * soon},
		{"with one beyond any clock and back", 1<<63 - 1, soon},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			timer := opened(t)
			now := time.Now().Round(0)
			require.NoError(t, timer.Arm(now.Add(tt.first)))

			require.NoError(t, timer.Arm(now.Add(tt.second)))

			firedFrom(timer, now.Add(tt.second))
		})
	}
}
