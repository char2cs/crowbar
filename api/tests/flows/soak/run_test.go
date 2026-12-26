package soak_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/soak"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/env"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/phase"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/sampler"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/tally"
)

const (
	seriesArtifact = "soak-series.csv"
	reportArtifact = "soak-report.txt"
	scriptPath     = "../fixture/providers/claude-echo.yaml"
	fixturePath    = "../fixture/spaces/main"
)

func TestSoak(t *testing.T) {
	binary, err := daemon.LocateBinary(os.Getenv)
	if err != nil {
		t.Skipf("the soak suite drives a built crowbar: %v", err)
	}
	require.NoError(t, env.RequireFakes())
	duration, err := env.DurationFrom(os.Getenv)
	require.NoError(t, err)
	pace, err := env.PaceFrom(os.Getenv)
	require.NoError(t, err)
	workdir, err := os.MkdirTemp("", "soak-*")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(workdir)) })
	config := soak.Config{
		Binary:   binary,
		Tables:   os.DirFS("../binding"),
		Workdir:  workdir,
		Fixture:  fixturePath,
		Script:   scriptPath,
		Duration: duration,
		Pace:     pace,
	}
	record := &tally.Tally{}

	series, runErr := soak.Run(t.Context(), config, harness.WallClock(), record)

	keepReport(t, record, config)
	failure := errors.Join(runErr, phase.Verify(series, sampler.PlanWindow(duration)))
	if failure != nil {
		keepSeries(t, series)
	}
	require.NoError(t, failure)
}

func keepReport(
	t *testing.T,
	record *tally.Tally,
	config soak.Config,
) {
	t.Helper()
	var report bytes.Buffer
	require.NoError(t, record.WriteReport(&report, config.Duration, config.Pace))
	require.NoError(t, os.WriteFile(filepath.Join(t.ArtifactDir(), reportArtifact), report.Bytes(), 0o600))
	_, err := os.Stdout.Write(report.Bytes())
	require.NoError(t, err)
}

func keepSeries(
	t *testing.T,
	series sampler.Series,
) {
	t.Helper()
	var csv bytes.Buffer
	require.NoError(t, series.WriteCSV(&csv))
	require.NoError(t, os.WriteFile(filepath.Join(t.ArtifactDir(), seriesArtifact), csv.Bytes(), 0o600))
}
