package variant_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func threadJob(
	surface scenario.Surface,
	name scenario.Variant,
) variant.Job {
	return variant.Job{Case: variant.Case{ID: "UF-THR-03", Surface: surface, Variant: name}}
}

func TestWriteJUnitRoundTripsThroughTheRegistry(t *testing.T) {
	outcomes := []variant.Outcome{
		{Job: threadJob(scenario.SurfaceAPI, scenario.VariantSteady), Status: variant.StatusPassed},
		{Job: threadJob(scenario.SurfaceAPI, scenario.VariantDiskFull), Status: variant.StatusFailed, Err: errors.New("disk")},
		{Job: threadJob(scenario.SurfaceShell, scenario.VariantSteady), Status: variant.StatusSkipped, Err: variant.ErrSkipped},
	}
	var report bytes.Buffer
	require.NoError(t, variant.WriteJUnit(&report, registry.PlatformLinux, outcomes))
	results, err := registry.ParseJUnit(&report)
	require.NoError(t, err)
	require.Equal(t, []registry.Result{
		{ID: "UF-THR-03", Platform: registry.PlatformLinux, Surface: scenario.SurfaceAPI, Variant: scenario.VariantSteady, Passed: true},
		{ID: "UF-THR-03", Platform: registry.PlatformLinux, Surface: scenario.SurfaceAPI, Variant: scenario.VariantDiskFull},
		{ID: "UF-THR-03", Platform: registry.PlatformLinux, Surface: scenario.SurfaceShell, Variant: scenario.VariantSteady},
	}, results)
}

func TestWriteJUnitCountsAndMessages(t *testing.T) {
	failing := variant.Outcome{
		Job:    threadJob(scenario.SurfaceAPI, scenario.VariantSteady),
		Status: variant.StatusFailed,
		Err:    errors.New("kaput"),
	}
	var report bytes.Buffer
	require.NoError(t, variant.WriteJUnit(&report, registry.PlatformMacOS, []variant.Outcome{failing}))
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
	return 0, errBoom
}

func TestWriteJUnitReportsWriterFailure(t *testing.T) {
	require.ErrorIs(t, variant.WriteJUnit(brokenWriter{}, registry.PlatformLinux, nil), errBoom)
}
