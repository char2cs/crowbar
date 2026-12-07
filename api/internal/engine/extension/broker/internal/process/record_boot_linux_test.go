//go:build linux

package process_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRecordCarriesKernelBootID(t *testing.T) {
	want, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	require.NoError(t, err)
	fx := newFixture(t, testLimits())
	gate := newGate(t)
	fx.run(t, fx.shell(ownerA, holdScript, gate))

	_, rec := soleRecord(t, fx.runDir)
	require.Equal(t, strings.TrimSpace(string(want)), rec.Boot)
	openGate(t, gate)
}
