package xunit_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry/junit"
	"github.com/char2cs/crowbar/api/tests/flows/registry/result"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
	"github.com/char2cs/crowbar/api/tests/flows/variant/xunit"
)

func threadJob(
	surface kind.Surface,
	name condition.Variant,
) verdict.Job {
	return verdict.Job{Case: verdict.Case{ID: "UF-THR-03", Surface: surface, Variant: name}}
}

func TestWriteJUnitRoundTripsThroughTheRegistry(t *testing.T) {
	outcomes := []verdict.Outcome{
		{Job: threadJob(kind.SurfaceAPI, condition.VariantSteady), Status: verdict.StatusPassed},
		{Job: threadJob(kind.SurfaceAPI, condition.VariantDiskFull), Status: verdict.StatusFailed, Err: errors.New("disk")},
		{Job: threadJob(kind.SurfaceShell, condition.VariantSteady), Status: verdict.StatusSkipped, Err: verdict.ErrSkipped},
	}
	var report bytes.Buffer
	require.NoError(t, xunit.WriteJUnit(&report, result.PlatformLinux, outcomes))
	results, err := junit.ParseJUnit(&report)
	require.NoError(t, err)
	require.Equal(t, []result.Result{
		{ID: "UF-THR-03", Platform: result.PlatformLinux, Surface: kind.SurfaceAPI, Variant: condition.VariantSteady, Passed: true},
		{ID: "UF-THR-03", Platform: result.PlatformLinux, Surface: kind.SurfaceAPI, Variant: condition.VariantDiskFull},
		{ID: "UF-THR-03", Platform: result.PlatformLinux, Surface: kind.SurfaceShell, Variant: condition.VariantSteady},
	}, results)
}

func TestWriteJUnitCountsAndMessages(t *testing.T) {
	failing := verdict.Outcome{
		Job:    threadJob(kind.SurfaceAPI, condition.VariantSteady),
		Status: verdict.StatusFailed,
		Err:    errors.New("kaput"),
	}
	var report bytes.Buffer
	require.NoError(t, xunit.WriteJUnit(&report, result.PlatformMacOS, []verdict.Outcome{failing}))
	require.Contains(t, report.String(), `name="macos" tests="1" failures="1" skipped="0"`)
	require.Contains(t, report.String(), `<failure message="kaput">`)
}

type brokenWriter struct{}

func (brokenWriter) Write(
	[]byte,
) (
	int,
	error,
) {
	return 0, double.ErrBoom
}

func TestWriteJUnitReportsWriterFailure(t *testing.T) {
	require.ErrorIs(t, xunit.WriteJUnit(brokenWriter{}, result.PlatformLinux, nil), double.ErrBoom)
}
