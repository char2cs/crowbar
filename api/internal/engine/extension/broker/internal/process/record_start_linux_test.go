//go:build linux

package process_test

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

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
