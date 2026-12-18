package process_test

import (
	"os"
	"strconv"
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

const startTimeIndex = 19

func TestRecordCarriesLeaderStartTime(t *testing.T) {
	fx := newFixture(t, testLimits())
	gate := newGate(t)
	fx.run(t, fx.shell(ownerA, holdScript, gate))

	_, rec := soleRecord(t, fx.runDir)
	data, err := os.ReadFile("/proc/" + strconv.Itoa(rec.Group) + "/stat")
	require.NoError(t, err)
	text := string(data)
	fields := strings.Fields(text[strings.LastIndex(text, ")")+1:])
	require.Equal(t, fields[startTimeIndex], rec.Start)
	openGate(t, gate)
}
