package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestTelemetryProbeSpec_UnsetBoundsFallBackToTheDefaults(t *testing.T) {
	var probe spec.TelemetryProbeSpec

	assert.Equal(t, spec.DefaultCatalogTimeoutMS, probe.EffectiveTimeoutMS())
	assert.Equal(t, spec.DefaultCatalogMaxStdoutBytes, probe.EffectiveMaxStdoutBytes())
	assert.Equal(t, spec.DefaultCatalogMaxStderrBytes, probe.EffectiveMaxStderrBytes())
}

func TestTelemetryProbeSpec_DeclaredBoundsWin(t *testing.T) {
	probe := spec.TelemetryProbeSpec{TimeoutMS: 5, MaxStdoutBytes: 6, MaxStderrBytes: 7}

	assert.Equal(t, 5, probe.EffectiveTimeoutMS())
	assert.Equal(t, 6, probe.EffectiveMaxStdoutBytes())
	assert.Equal(t, 7, probe.EffectiveMaxStderrBytes())
}
