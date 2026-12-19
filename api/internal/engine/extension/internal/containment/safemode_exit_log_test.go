package containment_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
)

func exitTimes(
	exits []containment.SafemodeExit,
) (
	times []time.Time,
) {
	for _, exit := range exits {
		times = append(times, exit.At)
	}
	return times
}

func TestSafemodeExitLogKeepsOnlyTheLastThirtyMinutes(t *testing.T) {
	start := time.Unix(1_000, 0).UTC()
	log := containment.NewSafemodeExitLog(openRoot(t))
	offsets := []time.Duration{0, 10 * time.Minute, 31 * time.Minute}
	for _, offset := range offsets {
		require.NoError(t, log.Append(containment.SafemodeExit{At: start.Add(offset)}))
	}

	got, err := log.Recent(start.Add(31 * time.Minute))

	require.NoError(t, err)
	require.Equal(t, []time.Time{start.Add(10 * time.Minute), start.Add(31 * time.Minute)}, exitTimes(got))
}

func TestSafemodeExitLogRecentDropsStaleExitsWithoutAppend(t *testing.T) {
	start := time.Unix(1_000, 0).UTC()
	log := containment.NewSafemodeExitLog(openRoot(t))
	require.NoError(t, log.Append(containment.SafemodeExit{At: start, Blamed: []extension.ID{git}}))

	got, err := log.Recent(start.Add(containment.SafemodeExitWindow))

	require.NoError(t, err)
	require.Empty(t, got)
}

func TestSafemodeExitLogMissingFileIsEmpty(t *testing.T) {
	got, err := containment.NewSafemodeExitLog(openRoot(t)).Recent(time.Unix(1_000, 0))

	require.NoError(t, err)
	require.Empty(t, got)
}

func TestSafemodeExitLogClear(t *testing.T) {
	at := time.Unix(1_000, 0).UTC()
	log := containment.NewSafemodeExitLog(openRoot(t))
	require.NoError(t, log.Append(containment.SafemodeExit{At: at}))

	require.NoError(t, log.Clear())

	got, err := log.Recent(at)
	require.NoError(t, err)
	require.Empty(t, got)
}

func TestSafemodeExitLogFailsOnClosedRoot(t *testing.T) {
	log := containment.NewSafemodeExitLog(closedRoot(t))

	_, err := log.Recent(time.Unix(1_000, 0))
	require.Error(t, err)
	require.Error(t, log.Append(containment.SafemodeExit{At: time.Unix(1_000, 0)}))
	require.Error(t, log.Clear())
}
