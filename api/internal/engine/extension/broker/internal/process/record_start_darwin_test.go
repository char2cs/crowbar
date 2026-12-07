//go:build darwin

package process_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRecordCarriesLeaderStartStamp(t *testing.T) {
	fx := newFixture(t, testLimits())
	gate := newGate(t)
	fx.run(t, fx.shell(ownerA, holdScript, gate))

	_, rec := soleRecord(t, fx.runDir)
	require.Regexp(t, stampPattern, rec.Start)
	openGate(t, gate)
}
