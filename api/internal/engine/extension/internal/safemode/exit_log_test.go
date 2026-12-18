package safemode_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/safemode"
)

func exitTimes(
	exits []safemode.Exit,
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
	log := safemode.NewExitLog(openRoot(t))
	offsets := []time.Duration{0, 10 * time.Minute, 31 * time.Minute}
	for _, offset := range offsets {
		require.NoError(t, log.Append(safemode.Exit{At: start.Add(offset)}))
	}

	got, err := log.Recent(start.Add(31 * time.Minute))

	require.NoError(t, err)
	require.Equal(t, []time.Time{start.Add(10 * time.Minute), start.Add(31 * time.Minute)}, exitTimes(got))
}

func TestSafemodeExitLogRecentDropsStaleExitsWithoutAppend(t *testing.T) {
	start := time.Unix(1_000, 0).UTC()
	log := safemode.NewExitLog(openRoot(t))
	require.NoError(t, log.Append(safemode.Exit{At: start, Blamed: []domain.ExtensionID{git}}))

	got, err := log.Recent(start.Add(safemode.SafemodeExitWindow))

	require.NoError(t, err)
	require.Empty(t, got)
}

func TestSafemodeExitLogMissingFileIsEmpty(t *testing.T) {
	got, err := safemode.NewExitLog(openRoot(t)).Recent(time.Unix(1_000, 0))

	require.NoError(t, err)
	require.Empty(t, got)
}

func TestSafemodeExitLogClear(t *testing.T) {
	at := time.Unix(1_000, 0).UTC()
	log := safemode.NewExitLog(openRoot(t))
	require.NoError(t, log.Append(safemode.Exit{At: at}))

	require.NoError(t, log.Clear())

	got, err := log.Recent(at)
	require.NoError(t, err)
	require.Empty(t, got)
}

func TestSafemodeExitLogFailsOnClosedRoot(t *testing.T) {
	log := safemode.NewExitLog(closedRoot(t))

	_, err := log.Recent(time.Unix(1_000, 0))
	require.Error(t, err)
	require.Error(t, log.Append(safemode.Exit{At: time.Unix(1_000, 0)}))
	require.Error(t, log.Clear())
}
