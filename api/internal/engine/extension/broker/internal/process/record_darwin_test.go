package process_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const stampPattern = `^\d+\.\d{6}$`

func TestRecordCarriesKernelBootTime(t *testing.T) {
	fx := newFixture(t, testLimits())
	gate := newGate(t)
	fx.run(t, fx.shell(ownerA, holdScript, gate))

	_, rec := soleRecord(t, fx.runDir)
	require.Regexp(t, stampPattern, rec.Boot)
	openGate(t, gate)
}

func TestRecordCarriesLeaderStartStamp(t *testing.T) {
	fx := newFixture(t, testLimits())
	gate := newGate(t)
	fx.run(t, fx.shell(ownerA, holdScript, gate))

	_, rec := soleRecord(t, fx.runDir)
	require.Regexp(t, stampPattern, rec.Start)
	openGate(t, gate)
}
