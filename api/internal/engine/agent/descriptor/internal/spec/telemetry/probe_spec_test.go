package telemetry_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/catalog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/telemetry"
)

func TestTelemetryProbeSpec_UnsetBoundsFallBackToTheDefaults(t *testing.T) {
	var probe telemetry.ProbeSpec

	assert.Equal(t, catalog.DefaultCatalogTimeoutMS, probe.EffectiveTimeoutMS())
	assert.Equal(t, catalog.DefaultCatalogMaxStdoutBytes, probe.EffectiveMaxStdoutBytes())
	assert.Equal(t, catalog.DefaultCatalogMaxStderrBytes, probe.EffectiveMaxStderrBytes())
}

func TestTelemetryProbeSpec_DeclaredBoundsWin(t *testing.T) {
	probe := telemetry.ProbeSpec{TimeoutMS: 5, MaxStdoutBytes: 6, MaxStderrBytes: 7}

	assert.Equal(t, 5, probe.EffectiveTimeoutMS())
	assert.Equal(t, 6, probe.EffectiveMaxStdoutBytes())
	assert.Equal(t, 7, probe.EffectiveMaxStderrBytes())
}
